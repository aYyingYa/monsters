//go:build windows

package floating

import (
	"errors"
	"unsafe"
)

// #region 采集镜像窗口原生配置

// ConfigureCaptureMirrorWindow 将当前进程窗口配置为普通非透明离屏工具窗口（供 WGC 按句柄直出）。
// 幂等设计：样式或离屏位置未偏离目标时不重复写样式与 SetWindowPos，避免看门狗周期调用引发重绘抖动。
// 绝不最小化、绝不 SW_HIDE、绝不设置 DWM Cloak，确保窗口始终持有活跃的 DWM 重定向表面。
func ConfigureCaptureMirrorWindow() error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	var bounds rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	if ret == 0 {
		return errors.New("读取采集镜像窗口矩形失败")
	}
	// 使用物理像素宽高而非 DIP 常量，防止 125%/150% 缩放下窗口尺寸被拉伸变形
	width := int(bounds.Right - bounds.Left)
	height := int(bounds.Bottom - bounds.Top)
	if width <= 0 || height <= 0 {
		return errors.New("采集镜像窗口尺寸尚未就绪")
	}

	style, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle))
	nextStyle := captureMirrorStyle(style)
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	nextExStyle := captureMirrorExStyle(exStyle)

	styleChanged := nextStyle != style || nextExStyle != exStyle
	if nextStyle != style {
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle), nextStyle)
	}
	if nextExStyle != exStyle {
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle), nextExStyle)
	}

	positionChanged := bounds.Left != CaptureMirrorOffscreenX || bounds.Top != CaptureMirrorOffscreenY
	if !styleChanged && !positionChanged {
		return nil
	}
	offscreenX := int(CaptureMirrorOffscreenX)
	offscreenY := int(CaptureMirrorOffscreenY)
	flags := uintptr(swpNoZOrder | swpNoActivate | swpFrameChanged)
	posResult, _, _ := procSetWindowPos.Call(
		hwnd,
		0,
		uintptr(offscreenX),
		uintptr(offscreenY),
		uintptr(width),
		uintptr(height),
		flags,
	)
	if posResult == 0 {
		return errors.New("移动采集镜像窗口到离屏坐标失败")
	}
	return nil
}

// #endregion
