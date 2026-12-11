//go:build windows

package tray

import (
	"os"
	"sync"
	"syscall"
	"unsafe"
)

// #region 托盘回调与右键菜单

var (
	// trayCallbackMu 托盘回调读写互斥锁
	trayCallbackMu sync.RWMutex
	// trayOnShow 显示主窗口回调
	trayOnShow func()
	// trayOnQuit 退出应用回调
	trayOnQuit func()
)

// setTrayCallbacks 保存托盘事件回调
func setTrayCallbacks(onShow, onQuit func()) {
	trayCallbackMu.Lock()
	defer trayCallbackMu.Unlock()
	trayOnShow = onShow
	trayOnQuit = onQuit
}

// handleTrayCallback 分发托盘鼠标事件：左键唤起主窗口，右键弹出操作菜单
func handleTrayCallback(hwnd uintptr, lParam uintptr) {
	switch uint32(lParam) {
	case wmLButtonUp, wmLButtonDblClk:
		trayCallbackMu.RLock()
		callback := trayOnShow
		trayCallbackMu.RUnlock()
		if callback != nil {
			go callback()
		}
	case wmRButtonUp:
		showTrayContextMenu(hwnd)
	}
}

// showTrayContextMenu 在鼠标位置弹出托盘右键菜单并分发命令
func showTrayContextMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	showText, err := syscall.UTF16PtrFromString("显示主窗口")
	if err != nil {
		return
	}
	quitText, err := syscall.UTF16PtrFromString("退出")
	if err != nil {
		return
	}
	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdShowMain, uintptr(unsafe.Pointer(showText)))
	_, _, _ = procAppendMenuW.Call(menu, mfString, cmdQuitApp, uintptr(unsafe.Pointer(quitText)))
	var cursor point
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	// 置前台确保点击菜单外部时菜单能正常收起
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	flags := uintptr(tpmReturnCmd | tpmRightButton | tpmNoNotify)
	cmd, _, _ := procTrackPopupMenu.Call(menu, flags, uintptr(cursor.X), uintptr(cursor.Y), 0, hwnd, 0)
	_, _, _ = procPostMessageW.Call(hwnd, wmNull, 0, 0)
	switch uint32(cmd) {
	case cmdShowMain:
		trayCallbackMu.RLock()
		callback := trayOnShow
		trayCallbackMu.RUnlock()
		if callback != nil {
			go callback()
		}
	case cmdQuitApp:
		trayCallbackMu.RLock()
		callback := trayOnQuit
		trayCallbackMu.RUnlock()
		if callback != nil {
			go callback()
		}
	}
}

// mustExecutablePath 获取当前可执行文件路径（失败时返回空串）
func mustExecutablePath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

// #endregion
