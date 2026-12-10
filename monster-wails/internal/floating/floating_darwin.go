//go:build darwin

package floating

/*
#cgo LDFLAGS: -framework Cocoa
#include "floating_darwin.h"
*/
import "C"

import "fmt"

// #region macOS 浮窗原生能力

// SetClickThrough 设置浮窗鼠标穿透（开启后鼠标事件直接透传到下层窗口；未匹配到浮窗时返回错误供重试）
func SetClickThrough(enabled bool) error {
	matched := int(C.setFloatingClickThrough(C.bool(enabled)))
	if matched == 0 {
		return fmt.Errorf("未找到可设置穿透的无边框浮窗（enabled=%v）", enabled)
	}
	return nil
}

// ConfigureWindow 配置浮窗进程的原生窗口行为（隐藏 Dock 图标、忽略窗口循环、真透明、跨空间置顶）
func ConfigureWindow() {
	C.configureFloatingWindow()
}

// GetWindowPosition 读取浮窗左上角相对主屏左上角的逻辑坐标
func GetWindowPosition() (int, int, error) {
	var x, y C.int
	if C.getFloatingWindowPosition(&x, &y) == 0 {
		return 0, 0, fmt.Errorf("未找到浮窗窗口")
	}
	return int(x), int(y), nil
}

// SetWindowPosition 按相对主屏左上角的逻辑坐标移动浮窗
func SetWindowPosition(x, y int) error {
	if C.setFloatingWindowPosition(C.int(x), C.int(y)) == 0 {
		return fmt.Errorf("未找到浮窗窗口")
	}
	return nil
}

// CenterWindow 将浮窗在当前屏幕居中
func CenterWindow() error {
	if C.centerFloatingWindow() == 0 {
		return fmt.Errorf("未找到浮窗窗口")
	}
	return nil
}

// isFloatingStyleMask 判断原生窗口样式掩码是否为无边框浮窗（不含 Titled 位）
func isFloatingStyleMask(mask uintptr) bool {
	return C.isFloatingWindowStyleMask(C.ulong(mask)) == 1
}

// #endregion
