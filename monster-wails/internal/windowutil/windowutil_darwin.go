//go:build darwin

package windowutil

/*
#cgo LDFLAGS: -framework Cocoa
#include "windowutil_darwin.h"
*/
import "C"

import "sync"

// #region macOS 主窗口生命周期钩子

var (
	// hooksMu 钩子回调读写互斥锁
	hooksMu sync.RWMutex
	// onWindowClose 窗口关闭按钮回调
	onWindowClose func()
	// onDockReopen Dock 图标唤回回调
	onDockReopen func()
)

// InstallMainWindowHooks 接管 macOS 窗口关闭按钮与 Dock 图标唤回（返回是否成功接管窗口关闭）
func InstallMainWindowHooks(onClose, onReopen func()) bool {
	hooksMu.Lock()
	onWindowClose = onClose
	onDockReopen = onReopen
	hooksMu.Unlock()
	return C.installMainWindowHooks() == 1
}

//export goMainWindowCloseRequested
func goMainWindowCloseRequested() {
	hooksMu.RLock()
	callback := onWindowClose
	hooksMu.RUnlock()
	if callback != nil {
		go callback()
	}
}

//export goMainWindowReopenRequested
func goMainWindowReopenRequested() {
	hooksMu.RLock()
	callback := onDockReopen
	hooksMu.RUnlock()
	if callback != nil {
		go callback()
	}
}

// DescribeMainWindow macOS 主窗口由系统与 Wails Runtime 管理
func DescribeMainWindow() string {
	return "darwin native window"
}

// EnsureMainWindowVisible macOS 保留系统窗口位置，无需强制归位
func EnsureMainWindowVisible() (string, error) {
	return "darwin native window", nil
}

// #endregion
