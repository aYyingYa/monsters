#!/usr/bin/env bash
# Gitee 一键发版脚本：自动创建公开仓库（如缺失）、创建/更新当前版本 Release 并上传双端更新包与 SHA256 校验文件
# 用法：
#   1. 先执行 ./monster-wails/build.sh 构建产物
#   2. 执行 GITEE_TOKEN=<你的私人令牌> ./monster-wails/release.sh（或不带环境变量运行，终端隐藏输入令牌）
# 可选环境变量：
#   GITEE_OWNER   指定 Gitee 用户名/组织（默认通过令牌自动获取）
#   GITEE_REPO    指定仓库名（默认 monsters）
#   GITEE_API_BASE 自定义 API 根地址（默认 https://gitee.com/api/v5，主要用于本地模拟测试）
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
export MONSTER_SCRIPT_DIR="$SCRIPT_DIR"
export MONSTER_REPO_ROOT="$REPO_ROOT"

python3 - <<'PY'
from __future__ import annotations

import getpass
import hashlib
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request
import uuid

SCRIPT_DIR = os.environ["MONSTER_SCRIPT_DIR"]
REPO_ROOT = os.environ["MONSTER_REPO_ROOT"]
API_BASE = os.environ.get("GITEE_API_BASE", "https://gitee.com/api/v5").rstrip("/")
REPO_NAME = os.environ.get("GITEE_REPO", "monsters").strip()
TIMEOUT_SECONDS = 30


def has_controlling_tty() -> bool:
    try:
        fd = os.open("/dev/tty", os.O_RDONLY | os.O_NOCTTY)
        os.close(fd)
        return True
    except OSError:
        return False


def read_token() -> str:
    token = os.environ.get("GITEE_TOKEN", "").strip()
    if not token and has_controlling_tty():
        token = getpass.getpass("请输入 Gitee 私人令牌（输入不回显）: ").strip()
    if not token:
        sys.exit("错误：未提供 Gitee 私人令牌，请设置 GITEE_TOKEN 环境变量或在终端中运行")
    return token


def api_request(token: str, method: str, path: str, fields: dict | None = None, file_path: str | None = None, use_json: bool = False):
    url = f"{API_BASE}{path}"
    headers = {"Accept": "application/json", "User-Agent": "monster-wails-release"}
    body = None
    if file_path is not None:
        boundary = f"----MonsterRelease{uuid.uuid4().hex}"
        headers["Content-Type"] = f"multipart/form-data; boundary={boundary}"
        chunks = []
        for key, value in (fields or {}).items():
            chunks.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"{key}\"\r\n\r\n{value}\r\n".encode())
        filename = os.path.basename(file_path)
        chunks.append(
            f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{filename}\"\r\n"
            f"Content-Type: application/octet-stream\r\n\r\n".encode()
        )
        with open(file_path, "rb") as handle:
            chunks.append(handle.read())
        chunks.append(f"\r\n--{boundary}--\r\n".encode())
        body = b"".join(chunks)
    elif fields is not None and use_json:
        body = json.dumps({"access_token": token, **fields}).encode()
        headers["Content-Type"] = "application/json;charset=UTF-8"
    elif fields is not None:
        payload = {"access_token": token, **fields}
        body = urllib.parse.urlencode(payload).encode()
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    else:
        separator = "&" if "?" in url else "?"
        url = f"{url}{separator}{urllib.parse.urlencode({'access_token': token})}"

    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
            raw = resp.read()
            return resp.status, json.loads(raw.decode()) if raw else {}
    except urllib.error.HTTPError as exc:
        raw = exc.read()
        try:
            payload = json.loads(raw.decode()) if raw else {}
        except json.JSONDecodeError:
            payload = {"message": raw.decode(errors="replace")[:200]}
        return exc.code, payload


def must_ok(status: int, payload, action: str):
    if status not in (200, 201):
        message = payload.get("message", payload) if isinstance(payload, dict) else payload
        sys.exit(f"错误：{action}失败（HTTP {status}）：{message}")
    return payload


def extract_changelog(version: str) -> str:
    changelog_path = os.path.join(REPO_ROOT, "CHANGELOG.md")
    if not os.path.exists(changelog_path):
        return f"Monster v{version} 版本发布"
    with open(changelog_path, encoding="utf-8") as handle:
        content = handle.read()
    pattern = rf"^##\s+\[{re.escape(version)}\][^\n]*\n(.*?)(?=^##\s+\[|\Z)"
    match = re.search(pattern, content, flags=re.MULTILINE | re.DOTALL)
    if not match:
        return f"Monster v{version} 版本发布"
    return match.group(1).strip()


def verify_artifacts() -> list[str]:
    bin_dir = os.path.join(SCRIPT_DIR, "build", "bin")
    names = ["monster-wails-windows-amd64.zip", "monster-wails-macos-arm64.zip", "checksums.txt"]
    paths = [os.path.join(bin_dir, name) for name in names]
    for path in paths:
        if not os.path.isfile(path):
            sys.exit(f"错误：缺少构建产物 {path}，请先执行 ./monster-wails/build.sh")
    expected = {}
    with open(paths[2], encoding="utf-8") as handle:
        for line in handle:
            parts = line.split()
            if len(parts) == 2:
                expected[parts[1]] = parts[0].lower()
    for path in paths[:2]:
        digest = hashlib.sha256()
        with open(path, "rb") as handle:
            for block in iter(lambda: handle.read(65536), b""):
                digest.update(block)
        if expected.get(os.path.basename(path)) != digest.hexdigest():
            sys.exit(f"错误：{os.path.basename(path)} 的 SHA256 与 checksums.txt 不一致，请重新执行 build.sh")
    return paths


def sync_gitee_owner_constant(owner: str) -> bool:
    gitee_go = os.path.join(SCRIPT_DIR, "internal", "updater", "gitee.go")
    if not os.path.exists(gitee_go):
        return False
    with open(gitee_go, encoding="utf-8") as handle:
        source = handle.read()
    match = re.search(r'DefaultOwner\s*=\s*"([^"]+)"', source)
    if match and match.group(1) != owner:
        print(f"提示：客户端当前默认 Gitee 用户名为 {match.group(1)}，已自动更新为 {owner}（internal/updater/gitee.go）")
        updated = source[:match.start(1)] + owner + source[match.end(1):]
        with open(gitee_go, "w", encoding="utf-8") as handle:
            handle.write(updated)
        return True
    return False


def main() -> None:
    token = read_token()
    with open(os.path.join(SCRIPT_DIR, "wails.json"), encoding="utf-8") as handle:
        version = json.load(handle)["info"]["productVersion"]
    tag = f"v{version}"
    notes = extract_changelog(version)

    user = must_ok(*api_request(token, "GET", "/user"), "获取 Gitee 用户信息")
    owner = os.environ.get("GITEE_OWNER", "").strip() or user.get("login", "")
    if not owner:
        sys.exit("错误：无法获取 Gitee 用户名")

    # 先同步客户端内置的 Gitee 用户名；若发生变更必须重新构建，避免上传内置旧路径的安装包
    if sync_gitee_owner_constant(owner):
        print("==> DefaultOwner 已变更，正在重新执行 build.sh 构建最新产物...")
        subprocess.run([os.path.join(SCRIPT_DIR, "build.sh")], check=True)
    artifacts = verify_artifacts()

    status, repo = api_request(token, "GET", f"/repos/{owner}/{REPO_NAME}")
    if status == 404:
        print(f"==> 仓库 {owner}/{REPO_NAME} 不存在，正在创建公开仓库...")
        repo = must_ok(*api_request(token, "POST", "/user/repos", fields={
            "name": REPO_NAME,
            "description": "Monster 怪物计数器更新发布仓库",
            "private": False,
            "auto_init": True,
        }, use_json=True), "创建公开仓库")
    else:
        must_ok(status, repo, "查询仓库")

    repo = repo or {}
    if repo.get("private") is True:
        print("==> 检测到仓库当前为私有，正在切换为公开仓库...")
        must_ok(*api_request(token, "PATCH", f"/repos/{owner}/{REPO_NAME}", fields={
            "name": REPO_NAME,
            "private": False,
        }, use_json=True), "切换公开仓库")

    target_branch = repo.get("default_branch") or "master"
    release_title = f"Monster v{version}"

    # 注意：Gitee 在 Tag 无对应 Release 时可能返回 HTTP 200 + null，而非 404
    status, rel = api_request(token, "GET", f"/repos/{owner}/{REPO_NAME}/releases/tags/{tag}")
    release_id = rel.get("id") if isinstance(rel, dict) else None
    if status == 404 or not release_id:
        print(f"==> 正在创建 Release {tag}...")
        rel = must_ok(*api_request(token, "POST", f"/repos/{owner}/{REPO_NAME}/releases", fields={
            "tag_name": tag,
            "name": release_title,
            "body": notes,
            "target_commitish": target_branch,
        }), "创建 Release")
        release_id = rel["id"]
    else:
        print(f"==> Release {tag} 已存在，正在更新说明...")
        must_ok(*api_request(token, "PATCH", f"/repos/{owner}/{REPO_NAME}/releases/{release_id}", fields={
            "tag_name": tag,
            "name": release_title,
            "body": notes,
        }), "更新 Release")

    existing = must_ok(*api_request(token, "GET", f"/repos/{owner}/{REPO_NAME}/releases/{release_id}/attach_files"), "查询附件")
    existing_by_name = {item.get("name"): item.get("id") for item in (existing or [])}
    for path in artifacts:
        filename = os.path.basename(path)
        if filename in existing_by_name:
            must_ok(*api_request(token, "DELETE", f"/repos/{owner}/{REPO_NAME}/releases/{release_id}/attach_files/{existing_by_name[filename]}"), f"删除旧附件 {filename}")
        print(f"==> 正在上传 {filename}...")
        must_ok(*api_request(token, "POST", f"/repos/{owner}/{REPO_NAME}/releases/{release_id}/attach_files",
                             fields={"access_token": token}, file_path=path), f"上传 {filename}")

    print(f"\n发版成功：{owner}/{REPO_NAME} {tag}")
    print(f"Release 地址：https://gitee.com/{owner}/{REPO_NAME}/releases/tag/{tag}")
    print("提示：Gitee 新建公开仓库需通过平台安全审核后才允许匿名访问；若客户端提示「尚未发布版本」，请登录 Gitee 在「仓库 → 管理 → 仓库设置」中确认公开状态。")


if __name__ == "__main__":
    main()
PY
