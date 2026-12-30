package floating

import "testing"

// #region 采集镜像窗口双态样式与门控协议纯函数测试

// TestCaptureMirrorExStyles 验证放行态与隐藏态互斥满足 WGC Alt+Tab 资格与隐藏工具窗要求
func TestCaptureMirrorExStyles(t *testing.T) {
	if wsExTransparent != 0x00000020 || wsExLayered != 0x00080000 || wsExNoRedirectionBitmap != 0x00200000 || wsExNoActivate != 0x08000000 {
		t.Fatalf("Win32 扩展样式位常量值异常，请核对 ABI 定义")
	}
	dirtyExStyle := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow |
		wsExToolWindow | wsExNoActivate | wsExTopMost

	readyStyle := captureMirrorWgcReadyExStyle(dirtyExStyle)
	// WGC 建项放行态：绝不含 TOOLWINDOW / NOACTIVATE / LAYERED / TRANSPARENT / NOREDIR / APPWINDOW
	readyForbidden := wsExToolWindow | wsExNoActivate | wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow
	if readyStyle&readyForbidden != 0 {
		t.Errorf("WGC 放行态残留禁用扩展位: 0x%x", readyStyle&readyForbidden)
	}
	if readyStyle&wsExTopMost == 0 {
		t.Errorf("WGC 放行态不应误删无关扩展位（如 TOPMOST 扰动位）: 0x%x", readyStyle)
	}

	hiddenStyle := captureMirrorHiddenExStyle(dirtyExStyle)
	// 隐藏稳态：必须含 TOOLWINDOW + NOACTIVATE，且不含 LAYERED / TRANSPARENT / NOREDIR / APPWINDOW
	hiddenMustHave := wsExToolWindow | wsExNoActivate
	if hiddenStyle&hiddenMustHave != hiddenMustHave {
		t.Errorf("隐藏态缺少 TOOLWINDOW/NOACTIVATE: 实得 0x%x", hiddenStyle)
	}
	hiddenForbidden := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow
	if hiddenStyle&hiddenForbidden != 0 {
		t.Errorf("隐藏态残留分层/穿透/无重定向/AppWindow 位: 0x%x", hiddenStyle&hiddenForbidden)
	}
}

// TestCaptureMirrorStyle 验证镜像窗普通样式保留 WS_POPUP 与 WS_VISIBLE 且不含任何边框样式位
func TestCaptureMirrorStyle(t *testing.T) {
	dirtyStyle := wsBorder | wsDlgFrame | wsCaption | wsThickFrame | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsVisible
	got := captureMirrorStyle(dirtyStyle)
	if got&wsPopup == 0 || got&wsVisible == 0 {
		t.Errorf("镜像窗普通样式应含 WS_POPUP 与 WS_VISIBLE，实得 0x%x", got)
	}
	if got&wsFrameMask != 0 {
		t.Errorf("镜像窗普通样式不应残留边框样式位: 0x%x", got&wsFrameMask)
	}
}

// TestCaptureMirrorOffscreenPosition 验证离屏坐标为负数、避开最小化坐标且零像素接触常规主屏区域
func TestCaptureMirrorOffscreenPosition(t *testing.T) {
	const minimizedVirtualCoordinate = -32000
	if CaptureMirrorOffscreenX >= 0 || CaptureMirrorOffscreenY >= 0 {
		t.Errorf("离屏坐标必须为负数: (%d, %d)", CaptureMirrorOffscreenX, CaptureMirrorOffscreenY)
	}
	if CaptureMirrorOffscreenX == minimizedVirtualCoordinate || CaptureMirrorOffscreenY == minimizedVirtualCoordinate {
		t.Errorf("离屏坐标不得等于最小化虚拟坐标 %d", minimizedVirtualCoordinate)
	}
	const windowWidth = 340
	const windowHeight = 240
	if CaptureMirrorOffscreenX+windowWidth >= 0 || CaptureMirrorOffscreenY+windowHeight >= 0 {
		t.Errorf("窗口右下边界必须仍小于 0，确保零像素接触主屏/常规正坐标副屏")
	}
}

// TestCaptureMirrorGateEventNames 验证与 GameCast C++ 端约定的命名事件名逐字一致
func TestCaptureMirrorGateEventNames(t *testing.T) {
	const hwnd uintptr = 0x270d72
	if got := captureMirrorGateOpenEventName(hwnd); got != `Local\WgcCaptureGate.Open.270d72` {
		t.Errorf("放行事件名不一致: %q", got)
	}
	if got := captureMirrorGateAckEventName(hwnd); got != `Local\WgcCaptureGate.Ack.270d72` {
		t.Errorf("应答事件名不一致: %q", got)
	}
}

// #endregion
