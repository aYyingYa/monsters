#!/usr/bin/env bash
# 三端一键构建脚本：并行构建 Web 前端、Windows 桌面端（exe + zip）、macOS 桌面端（app + 中文本地化注入）
# 用法：在仓库任意目录执行 ./monster-wails/build.sh
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
WAILS_FRONTEND_DIR="$SCRIPT_DIR/frontend"
APP_RESOURCES="$SCRIPT_DIR/build/bin/monster-wails.app/Contents/Resources"

# 定位 Wails CLI
WAILS_BIN="$(command -v wails || true)"
if [ -z "$WAILS_BIN" ]; then
  WAILS_BIN="$HOME/go/bin/wails"
fi
if [ ! -x "$WAILS_BIN" ]; then
  echo "错误：未找到可执行的 wails CLI（请确认已安装 Wails v2）" >&2
  exit 1
fi

# 备份 yarn.lock 与清理临时产物（防止 wails build 内的 npm install 污染 lockfile，退出时自动恢复）
YARN_LOCK_BACKUP="$(mktemp)"
TEMP_LOG_DIR="$(mktemp -d)"
cp "$WAILS_FRONTEND_DIR/yarn.lock" "$YARN_LOCK_BACKUP"

cleanup() {
  cp "$YARN_LOCK_BACKUP" "$WAILS_FRONTEND_DIR/yarn.lock"
  rm -f "$WAILS_FRONTEND_DIR/package-lock.json"
  rm -rf "$TEMP_LOG_DIR" "$YARN_LOCK_BACKUP"
}
trap cleanup EXIT

# 1. 校验各端版本号一致
echo "==> [1/3] 校验版本号一致性..."
python3 - "$REPO_ROOT" "$SCRIPT_DIR" <<'PY'
import json, re, sys
root, wails_dir = sys.argv[1], sys.argv[2]
v_web = json.load(open(f"{root}/package.json", encoding="utf-8"))["version"]
v_front = json.load(open(f"{wails_dir}/frontend/package.json", encoding="utf-8"))["version"]
v_wails = json.load(open(f"{wails_dir}/wails.json", encoding="utf-8"))["info"]["productVersion"]
m = re.search(r'appVersion\s*=\s*"([^"]+)"', open(f"{wails_dir}/main.go", encoding="utf-8").read())
v_go = m.group(1) if m else ""
versions = {"package.json": v_web, "frontend/package.json": v_front, "wails.json": v_wails, "main.go": v_go}
if len(set(versions.values())) != 1 or not v_go:
    print(f"错误：版本号不一致 {versions}，请先统一版本号再构建", file=sys.stderr)
    sys.exit(1)
print(f"    版本号一致：v{v_go}")
PY

# Web 前端构建（浏览器版，输出到根目录 dist/）
build_web() {
  cd "$REPO_ROOT"
  if [ ! -x "node_modules/.bin/vite" ]; then
    npm install
  fi
  npm run build
}

# Wails 桌面端构建（Windows 与 macOS 共用 frontend/dist 与绑定目录，串行执行避免踩踏）
build_desktop() {
  cd "$SCRIPT_DIR"
  echo "==> 构建 Windows 桌面端 (windows/amd64)..."
  "$WAILS_BIN" build -platform windows/amd64
  rm -f build/bin/monster-wails-windows-amd64.zip
  (cd build/bin && zip -q monster-wails-windows-amd64.zip monster.exe)

  echo "==> 构建 macOS 桌面端 (darwin/arm64)..."
  "$WAILS_BIN" build
  # 注入空的 zh-Hans.lproj / en.lproj，使系统打开/保存对话框按钮随系统语言显示中文
  mkdir -p "$APP_RESOURCES/zh-Hans.lproj" "$APP_RESOURCES/en.lproj"
  echo "    已注入本地化目录：$APP_RESOURCES/{zh-Hans,en}.lproj"

  echo "==> 打包 macOS 自动更新压缩包并生成 SHA256 校验文件..."
  rm -f build/bin/monster-wails-macos-arm64.zip
  ditto -c -k --sequesterRsrc --keepParent "$SCRIPT_DIR/build/bin/monster-wails.app" "$SCRIPT_DIR/build/bin/monster-wails-macos-arm64.zip"
  (cd "$SCRIPT_DIR/build/bin" && shasum -a 256 monster-wails-windows-amd64.zip monster-wails-macos-arm64.zip > checksums.txt)
}

# 2. 并行执行 Web 前端与 Wails 桌面端构建
echo "==> [2/3] 并行构建 Web 前端与桌面端（Windows + macOS）..."
build_web > "$TEMP_LOG_DIR/web.log" 2>&1 &
WEB_PID=$!
build_desktop > "$TEMP_LOG_DIR/desktop.log" 2>&1 &
DESKTOP_PID=$!

FAILED=0
if wait "$WEB_PID"; then
  echo "    Web 前端构建完成"
else
  echo "错误：Web 前端构建失败，日志如下：" >&2
  cat "$TEMP_LOG_DIR/web.log" >&2
  FAILED=1
fi

if wait "$DESKTOP_PID"; then
  echo "    桌面端（Windows + macOS）构建完成"
else
  echo "错误：桌面端构建失败，日志如下：" >&2
  cat "$TEMP_LOG_DIR/desktop.log" >&2
  FAILED=1
fi

if [ "$FAILED" -ne 0 ]; then
  exit 1
fi

# 3. 汇总输出三端产物
echo "==> [3/3] 三端构建全部成功，产物清单："
ls -lh "$REPO_ROOT/dist/index.html" \
  "$SCRIPT_DIR/build/bin/monster.exe" \
  "$SCRIPT_DIR/build/bin/monster-wails-windows-amd64.zip" \
  "$SCRIPT_DIR/build/bin/monster-wails-macos-arm64.zip" \
  "$SCRIPT_DIR/build/bin/checksums.txt" \
  "$SCRIPT_DIR/build/bin/monster-wails.app/Contents/MacOS/monster"
