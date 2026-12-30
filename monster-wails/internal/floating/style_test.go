package floating

import "testing"

// #region 浮窗去阴影样式计算测试

// TestStripWindowFrameStyle 验证剥除非客户区边框样式后保留弹出式与可见标志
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

// #region 工具窗口与鼠标穿透扩展样式测试

const (
	// wsExNoRedirectionBitmap DirectComposition 无重定向位图扩展样式（测试保留位使用）
	wsExNoRedirectionBitmap uintptr = 0x00200000
	// wsExTopMost 置顶扩展样式位（测试无关位扰动使用）
	wsExTopMost uintptr = 0x00000008
)

// TestToToolWindowExStyle 验证工具窗口样式设置、AppWindow 清除与既有穿透位保留
func TestToToolWindowExStyle(t *testing.T) {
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

// TestClickThroughExStyle 表驱动验证穿透开关同时切换分层与穿透两位、关闭彻底清除并保留无关扩展位
func TestClickThroughExStyle(t *testing.T) {
	baseExStyle := wsExToolWindow | wsExNoRedirectionBitmap
	pollutedExStyle := baseExStyle | wsExLayered | wsExTransparent
	cases := []struct {
		name      string
		exStyle   uintptr
		enabled   bool
		wantStyle uintptr
	}{
		{
			name:      "干净样式开启穿透必须同时带分层与穿透位",
			exStyle:   baseExStyle,
			enabled:   true,
			wantStyle: baseExStyle | wsExTransparent | wsExLayered,
		},
		{
			name:      "干净样式关闭穿透保持两位清零",
			exStyle:   baseExStyle,
			enabled:   false,
			wantStyle: baseExStyle,
		},
		{
			name:      "历史分层残留开启穿透保持双位",
			exStyle:   pollutedExStyle,
			enabled:   true,
			wantStyle: baseExStyle | wsExTransparent | wsExLayered,
		},
		{
			name:      "历史分层残留关闭穿透同时清掉分层位",
			exStyle:   pollutedExStyle,
			enabled:   false,
			wantStyle: baseExStyle,
		},
		{
			name:      "v1.7.2到v1.8.1遗留仅穿透无分层开启后补齐分层位",
			exStyle:   baseExStyle | wsExTransparent,
			enabled:   true,
			wantStyle: baseExStyle | wsExTransparent | wsExLayered,
		},
		{
			name:      "仅分层无穿透开启穿透补齐穿透位",
			exStyle:   baseExStyle | wsExLayered,
			enabled:   true,
			wantStyle: baseExStyle | wsExTransparent | wsExLayered,
		},
		{
			name:      "非工具窗且带AppWindow关闭穿透",
			exStyle:   wsExAppWindow | wsExNoRedirectionBitmap | wsExLayered,
			enabled:   false,
			wantStyle: wsExToolWindow | wsExNoRedirectionBitmap,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			gotStyle := clickThroughExStyle(testCase.exStyle, testCase.enabled)
			if gotStyle != testCase.wantStyle {
				t.Errorf("clickThroughExStyle(0x%x, %v) = 0x%x，期望 0x%x", testCase.exStyle, testCase.enabled, gotStyle, testCase.wantStyle)
			}
		})
	}
}

// TestClickThroughStyleApplied 验证穿透/分层目标位回读判定只关注掩码位、不受其他样式位干扰
func TestClickThroughStyleApplied(t *testing.T) {
	baseExStyle := wsExToolWindow | wsExNoRedirectionBitmap
	targetStyle := baseExStyle | wsExTransparent
	cases := []struct {
		name        string
		actualStyle uintptr
		targetStyle uintptr
		wantApplied bool
	}{
		{
			name:        "目标位一致且其他位变化仍视为生效",
			actualStyle: targetStyle | wsExTopMost,
			targetStyle: targetStyle,
			wantApplied: true,
		},
		{
			name:        "穿透位未写入视为未生效",
			actualStyle: baseExStyle,
			targetStyle: targetStyle,
			wantApplied: false,
		},
		{
			name:        "分层残留未清理视为未生效",
			actualStyle: targetStyle | wsExLayered,
			targetStyle: targetStyle,
			wantApplied: false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if gotApplied := clickThroughStyleApplied(testCase.actualStyle, testCase.targetStyle); gotApplied != testCase.wantApplied {
				t.Errorf("clickThroughStyleApplied(0x%x, 0x%x) = %v，期望 %v", testCase.actualStyle, testCase.targetStyle, gotApplied, testCase.wantApplied)
			}
		})
	}
}

// #endregion

// #region DPI 换算测试

// TestDpiConversion 验证不同 DPI 下 DIP 与物理像素双向换算及非法 DPI 兜底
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
