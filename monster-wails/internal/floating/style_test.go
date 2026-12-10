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
