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
	// wsExToolWindow 工具窗口样式（不显示在任务栏与 Alt+Tab 列表）
	wsExToolWindow uintptr = 0x00000080
	// wsExAppWindow 强制显示在任务栏的应用窗口样式
	wsExAppWindow uintptr = 0x00040000
	// wsExTransparent 扩展穿透标志（用于切换浮窗是否忽略鼠标事件）
	wsExTransparent uintptr = 0x00000020
	// wsExLayered 分层窗口样式（桌面原浮窗鼠标穿透必须的分层位；采集镜像窗强制清除该位）
	wsExLayered uintptr = 0x00080000
	// clickThroughStyleMask SetClickThrough 写入后需要回读校验的穿透与分层样式掩码
	clickThroughStyleMask = wsExTransparent | wsExLayered
	// defaultDpi Windows 默认 DPI（100% 缩放）
	defaultDpi = 96
)

// stripWindowFrameStyle 剥除会产生 DWM 外层阴影的非客户区样式，返回纯弹出式浮窗样式
func stripWindowFrameStyle(style uintptr) uintptr {
	return (style &^ wsFrameMask) | wsPopup | wsVisible
}

// toToolWindowExStyle 转换为工具窗口扩展样式：隐藏任务栏图标与 Alt+Tab 条目，保留分层/穿透等其他标志位
func toToolWindowExStyle(style uintptr) uintptr {
	return (style | wsExToolWindow) &^ wsExAppWindow
}

// clickThroughExStyle 计算浮窗鼠标穿透开关对应的扩展样式（纯函数，与 Electron SetIgnoreMouseEvents 一致）。
// 开启时同时设置 WS_EX_LAYERED | WS_EX_TRANSPARENT：微软规定分层窗带 WS_EX_TRANSPARENT 才忽略形状穿透鼠标命中，
// 单独 WS_EX_TRANSPARENT 不能跳过 WebView2 子窗口输入；关闭时同时清除两位恢复纯 DirectComposition 非分层路径。
// 穿透只作用于桌面原浮窗，采集镜像窗有独立样式函数且强制清除 WS_EX_LAYERED，不受影响。
func clickThroughExStyle(exStyle uintptr, enabled bool) uintptr {
	nextExStyle := toToolWindowExStyle(exStyle) &^ (wsExTransparent | wsExLayered)
	if enabled {
		nextExStyle |= wsExTransparent | wsExLayered
	}
	return nextExStyle
}

// clickThroughStyleApplied 校验穿透与分层标志是否已写入目标扩展样式（忽略系统维护的其他标志位）
func clickThroughStyleApplied(actualExStyle, targetExStyle uintptr) bool {
	return (actualExStyle^targetExStyle)&clickThroughStyleMask == 0
}

// divRound 整数四舍五入（兼容负数向零截断，避免副屏负坐标偏移 1px）
func divRound(value, divisor int) int {
	if value >= 0 {
		return (value + divisor/2) / divisor
	}
	return (value - divisor/2) / divisor
}

// dipToPhysical 将前端 DIP 逻辑像素换算为 Win32 物理像素（四舍五入）
func dipToPhysical(pixels, dpi int) int {
	if dpi <= 0 {
		dpi = defaultDpi
	}
	return divRound(pixels*dpi, defaultDpi)
}

// physicalToDip 将 Win32 物理像素换算为前端 DIP 逻辑像素（四舍五入）
func physicalToDip(pixels, dpi int) int {
	if dpi <= 0 {
		dpi = defaultDpi
	}
	return divRound(pixels*defaultDpi, dpi)
}

// #endregion
