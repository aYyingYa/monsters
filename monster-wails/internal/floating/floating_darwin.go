//go:build darwin

package floating

/*
#cgo LDFLAGS: -framework Cocoa
#include "floating_darwin.h"
*/
import "C"

// #region macOS 浮窗原生能力

// SetClickThrough 设置浮窗鼠标穿透（开启后鼠标事件直接透传到下层窗口）
func SetClickThrough(enabled bool) error {
	C.setFloatingClickThrough(C.bool(enabled))
	return nil
}

// ConfigureWindow 配置浮窗进程的原生窗口行为（隐藏 Dock 图标、跨空间置顶）
func ConfigureWindow() {
	C.configureFloatingWindow()
}

// #endregion
