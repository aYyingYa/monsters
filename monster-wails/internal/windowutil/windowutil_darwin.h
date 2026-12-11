#ifndef MONSTER_WINDOWUTIL_DARWIN_H
#define MONSTER_WINDOWUTIL_DARWIN_H

/// 安装 macOS 主窗口关闭与 Dock 图标唤回钩子（返回 1 表示窗口关闭钩子安装成功，0 表示未找到 Wails 窗口代理）
int installMainWindowHooks(void);

#endif
