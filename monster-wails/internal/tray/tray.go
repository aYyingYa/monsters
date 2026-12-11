// Package tray 提供双端原生系统托盘能力（Windows Win32 Shell_NotifyIcon / macOS NSStatusBar），零三方依赖。
package tray

import (
	_ "embed"
	"sync"
)

// #region 托盘资源与生命周期

//go:embed appicon.png
var trayIconPNG []byte

var (
	// mu 托盘启停互斥锁
	mu sync.Mutex
	// running 标记当前进程托盘是否已启动
	running bool
)

// Start 启动系统托盘（左键/菜单显示主窗口，菜单退出应用；重复调用幂等）
func Start(onShow func(), onQuit func()) error {
	mu.Lock()
	defer mu.Unlock()
	if running {
		return nil
	}
	if err := startPlatform(trayIconPNG, onShow, onQuit); err != nil {
		return err
	}
	running = true
	return nil
}

// Stop 停止并移除系统托盘图标（未启动时为空操作）
func Stop() {
	mu.Lock()
	defer mu.Unlock()
	if !running {
		return
	}
	stopPlatform()
	running = false
}

// #endregion
