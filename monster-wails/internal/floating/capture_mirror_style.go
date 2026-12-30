package floating

// #region 采集镜像窗口样式常量与纯函数

const (
	// wsExNoActivate 不激活窗口样式位（防止镜像窗抢占用户前台焦点）
	wsExNoActivate uintptr = 0x08000000
	// wsExNoRedirectionBitmap 无重定向位图样式位（镜像窗必须清除以保留标准 DWM 重定向表面供 WGC 采集）
	wsExNoRedirectionBitmap uintptr = 0x00200000
	// CaptureMirrorOffscreenX 镜像窗离屏左上角 X 物理坐标（避开 -32000 最小化虚拟坐标）
	CaptureMirrorOffscreenX = -10000
	// CaptureMirrorOffscreenY 镜像窗离屏左上角 Y 物理坐标
	CaptureMirrorOffscreenY = -10000
)

// captureMirrorStyle 计算镜像窗普通样式：保留 WS_POPUP|WS_VISIBLE 并剥除边框，确保非最小化可见状态
func captureMirrorStyle(style uintptr) uintptr {
	return stripWindowFrameStyle(style)
}

// captureMirrorExStyle 计算镜像窗扩展样式：保留 WS_EX_TOOLWINDOW（不进 Alt+Tab/任务栏），
// 强制清除 WS_EX_LAYERED、WS_EX_TRANSPARENT、WS_EX_NOREDIRECTIONBITMAP，保证标准 DWM 重定向表面可被 WGC 句柄采集
func captureMirrorExStyle(exStyle uintptr) uintptr {
	next := toToolWindowExStyle(exStyle) | wsExNoActivate
	next &^= wsExLayered | wsExTransparent | wsExNoRedirectionBitmap
	return next
}

// #endregion
