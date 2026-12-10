package floating

// #region 浮窗样式常量（Win32 样式位定义，跨平台可测）

const (
	// wsBorder 细边框
	wsBorder uintptr = 0x00800000
	// wsDlgFrame 对话框边框
	wsDlgFrame uintptr = 0x00400000
	// wsCaption 标题栏
	wsCaption uintptr = 0x00C00000
	// wsThickFrame 可调粗细边框（DWM 阴影来源之一）
	wsThickFrame uintptr = 0x00040000
	// wsSysMenu 系统菜单
	wsSysMenu uintptr = 0x00080000
	// wsMinimizeBox 最小化按钮
	wsMinimizeBox uintptr = 0x00020000
	// wsMaximizeBox 最大化按钮
	wsMaximizeBox uintptr = 0x00010000
	// wsPopup 弹出式无边框窗口
	wsPopup uintptr = 0x80000000
	// wsVisible 可见标志
	wsVisible uintptr = 0x10000000
	// wsFrameMask 会产生非客户区边框/阴影的样式掩码
	wsFrameMask = wsBorder | wsDlgFrame | wsCaption | wsThickFrame | wsSysMenu | wsMinimizeBox | wsMaximizeBox
)

// stripWindowFrameStyle 剥除会产生 DWM 外层阴影的非客户区样式，返回纯弹出式浮窗样式
func stripWindowFrameStyle(style uintptr) uintptr {
	return (style &^ wsFrameMask) | wsPopup | wsVisible
}

// #endregion
