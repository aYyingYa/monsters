package floating

import "testing"

// #region 采集镜像窗口样式纯函数测试

const (
	// minimizedVirtualCoordinate Windows 最小化窗口虚拟左上角坐标（镜像窗必须避开）
	minimizedVirtualCoordinate = -32000
)

// TestCaptureMirrorExStyle 验证镜像窗扩展样式保留工具窗与不激活位、剥除分层/穿透/无重定向位图/AppWindow 位
func TestCaptureMirrorExStyle(t *testing.T) {
	if wsExTransparent != 0x00000020 || wsExLayered != 0x00080000 || wsExNoRedirectionBitmap != 0x00200000 || wsExNoActivate != 0x08000000 {
		t.Fatalf("Win32 扩展样式位常量值异常，请核对 ABI 定义")
	}
	dirtyExStyle := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow | wsExTopMost
	got := captureMirrorExStyle(dirtyExStyle)
	mustHave := wsExToolWindow | wsExNoActivate | wsExTopMost
	if got&mustHave != mustHave {
		t.Errorf("镜像窗扩展样式缺少必需位: 实得 0x%x，期望含 0x%x", got, mustHave)
	}
	mustNotHave := wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow
	if got&mustNotHave != 0 {
		t.Errorf("镜像窗扩展样式残留禁用位: 0x%x", got&mustNotHave)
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

// TestCaptureMirrorOffscreenCoordinates 验证离屏目标坐标位于负半轴且避开最小化虚拟坐标
func TestCaptureMirrorOffscreenCoordinates(t *testing.T) {
	if CaptureMirrorOffscreenX >= 0 || CaptureMirrorOffscreenY >= 0 {
		t.Errorf("离屏坐标必须为负数: (%d, %d)", CaptureMirrorOffscreenX, CaptureMirrorOffscreenY)
	}
	if CaptureMirrorOffscreenX == minimizedVirtualCoordinate || CaptureMirrorOffscreenY == minimizedVirtualCoordinate {
		t.Errorf("离屏坐标不得等于最小化虚拟坐标 %d", minimizedVirtualCoordinate)
	}
}

// #endregion
