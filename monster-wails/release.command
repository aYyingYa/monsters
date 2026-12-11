#!/usr/bin/env bash
# macOS 双击运行入口：自动定位仓库根目录，依次执行三端构建与 Gitee 一键发版
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

echo "==> [1/2] 开始三端一键构建..."
"$REPO_ROOT/monster-wails/build.sh"

echo ""
echo "==> [2/2] 开始发布到 Gitee Releases..."
"$REPO_ROOT/monster-wails/release.sh"

echo ""
read -r -p "全部完成，按回车键关闭本窗口..." || true
