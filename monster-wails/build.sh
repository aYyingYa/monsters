#!/bin/bash
# 构建桌面应用并注入 macOS 本地化目录
# 原理：系统打开/保存对话框语言跟随应用 bundle 声明的本地化，
# 注入空的 zh-Hans.lproj / en.lproj 后对话框按钮随系统语言显示中文（存储/取消/打开等）
set -euo pipefail

cd "$(dirname "$0")"

WAILS_BIN=$(command -v wails || true)
if [ -z "$WAILS_BIN" ]; then
  WAILS_BIN="$HOME/go/bin/wails"
fi

"$WAILS_BIN" build

APP_RESOURCES="build/bin/monster-wails.app/Contents/Resources"
mkdir -p "$APP_RESOURCES/zh-Hans.lproj" "$APP_RESOURCES/en.lproj"

echo "已注入本地化目录：$APP_RESOURCES/{zh-Hans,en}.lproj"
