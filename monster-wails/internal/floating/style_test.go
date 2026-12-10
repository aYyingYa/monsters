package floating

import "testing"

// #region 浮窗去阴影样式计算测试

func TestStripWindowFrameStyle(t *testing.T) {
	overlapped := wsCaption | wsThickFrame | wsSysMenu | wsMinimizeBox | wsMaximizeBox | wsVisible
	got := stripWindowFrameStyle(overlapped)
	if got&wsFrameMask != 0 {
		t.Errorf("剥除后仍残留边框/阴影样式位: 0x%x", got&wsFrameMask)
	}
	if got&wsPopup == 0 || got&wsVisible == 0 {
		t.Errorf("应保留 WS_POPUP 与 WS_VISIBLE，实际 0x%x", got)
	}
}

// #endregion

// #region 工具窗口扩展样式与 DPI 换算测试

func TestToToolWindowExStyle(t *testing.T) {
	const wsExTransparent = 0x00000020
	input := wsExAppWindow | wsExTransparent
	got := toToolWindowExStyle(input)
	if got&wsExToolWindow == 0 {
		t.Errorf("应设置 WS_EX_TOOLWINDOW，实际 0x%x", got)
	}
	if got&wsExAppWindow != 0 {
		t.Errorf("应清除 WS_EX_APPWINDOW，实际 0x%x", got)
	}
	if got&wsExTransparent == 0 {
		t.Errorf("应保留已有穿透样式位，实际 0x%x", got)
	}
}

func TestDpiConversion(t *testing.T) {
	cases := []struct {
		dip  int
		dpi  int
		phys int
	}{
		{dip: 100, dpi: 96, phys: 100},
		{dip: 100, dpi: 120, phys: 125},
		{dip: 100, dpi: 144, phys: 150},
		{dip: -1920, dpi: 120, phys: -2400},
		{dip: 200, dpi: 0, phys: 200},
	}
	for _, tc := range cases {
		if got := dipToPhysical(tc.dip, tc.dpi); got != tc.phys {
			t.Errorf("dipToPhysical(%d, %d) = %d，期望 %d", tc.dip, tc.dpi, got, tc.phys)
		}
		if got := physicalToDip(tc.phys, tc.dpi); got != tc.dip {
			t.Errorf("physicalToDip(%d, %d) = %d，期望 %d", tc.phys, tc.dpi, got, tc.dip)
		}
	}
}

// #endregion
