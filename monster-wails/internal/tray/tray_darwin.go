//go:build darwin

package tray

/*
#cgo LDFLAGS: -framework Cocoa
#include "tray_darwin.h"
*/
import "C"

import (
	"sync"
	"unsafe"
)

// #region macOS 原生状态栏托盘

var (
	// darwinCallbackMu 回调读写互斥锁
	darwinCallbackMu sync.RWMutex
	// darwinOnShow 显示主窗口回调
	darwinOnShow func()
	// darwinOnQuit 退出应用回调
	darwinOnQuit func()
)

// startPlatform 在主线程启动 macOS 状态栏图标与菜单
func startPlatform(png []byte, onShow, onQuit func()) error {
	darwinCallbackMu.Lock()
	darwinOnShow = onShow
	darwinOnQuit = onQuit
	darwinCallbackMu.Unlock()
	var ptr unsafe.Pointer
	if len(png) > 0 {
		ptr = unsafe.Pointer(&png[0])
	}
	C.startNativeTray(ptr, C.int(len(png)))
	return nil
}

// stopPlatform 移除 macOS 状态栏图标
func stopPlatform() {
	C.stopNativeTray()
}

//export goTrayShow
func goTrayShow() {
	darwinCallbackMu.RLock()
	callback := darwinOnShow
	darwinCallbackMu.RUnlock()
	if callback != nil {
		go callback()
	}
}

//export goTrayQuit
func goTrayQuit() {
	darwinCallbackMu.RLock()
	callback := darwinOnQuit
	darwinCallbackMu.RUnlock()
	if callback != nil {
		go callback()
	}
}

// #endregion
