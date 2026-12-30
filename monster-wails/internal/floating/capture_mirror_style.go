package floating

import "strconv"

// #region 采集镜像窗口样式常量与纯函数

const (
	// wsExNoActivate 不激活窗口样式位（隐藏态防止镜像窗抢占用户前台焦点；WGC 放行态需清除）
	wsExNoActivate uintptr = 0x08000000
	// wsExNoRedirectionBitmap 无重定向位图样式位（镜像窗必须清除以保留标准 DWM 重定向表面供 WGC 采集）
	wsExNoRedirectionBitmap uintptr = 0x00200000
	// CaptureMirrorOffscreenX 镜像窗零像素完全离屏左上角 X 物理坐标（避开 -32000 最小化坐标与所有显示器区域）
	CaptureMirrorOffscreenX = -10000
	// CaptureMirrorOffscreenY 镜像窗零像素完全离屏左上角 Y 物理坐标
	CaptureMirrorOffscreenY = -10000
	// captureMirrorGateOpenEventPrefix 通用 WGC 建项门控放行事件名前缀（仅协议命名空间，不含软件名；与 C++ mirror_wgc_gate.h 一致）
	captureMirrorGateOpenEventPrefix = "Local\\WgcCaptureGate.Open."
	// captureMirrorGateAckEventPrefix 通用 WGC 建项门控应答事件名前缀（与 C++ 端逐字一致）
	captureMirrorGateAckEventPrefix = "Local\\WgcCaptureGate.Ack."
	// captureMirrorGateLeaseMutexPrefix 会话级 WGC 门控租约互斥体名前缀（与 C++ mirror_wgc_gate.h 逐字一致）
	captureMirrorGateLeaseMutexPrefix = "Local\\WgcCaptureGate.Lease."
)

// captureMirrorStyle 计算镜像窗普通样式：保留 WS_POPUP|WS_VISIBLE 并剥除边框（实测该形态可被 WGC 建项）
func captureMirrorStyle(style uintptr) uintptr {
	return stripWindowFrameStyle(style)
}

// captureMirrorWgcReadyExStyle 计算门控放行态扩展样式（会话级采集端在 WGC 会话存活期保持该放行态）：
// WGC 仅接受 Alt+Tab 常规窗口建项与稳定会话，需清除 WS_EX_TOOLWINDOW 与 WS_EX_NOACTIVATE，
// 同时确保 WS_EX_LAYERED、WS_EX_TRANSPARENT、WS_EX_NOREDIRECTIONBITMAP、WS_EX_APPWINDOW 不残留
func captureMirrorWgcReadyExStyle(exStyle uintptr) uintptr {
	return exStyle &^ (wsExToolWindow | wsExNoActivate | wsExLayered | wsExTransparent | wsExNoRedirectionBitmap | wsExAppWindow)
}

// captureMirrorHiddenExStyle 计算隐藏态扩展样式（镜像稳态）：
// 恢复 WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE 隐藏 Alt+Tab/任务栏，同时清除分层、穿透与无重定向位图位
func captureMirrorHiddenExStyle(exStyle uintptr) uintptr {
	next := toToolWindowExStyle(exStyle) | wsExNoActivate
	next &^= wsExLayered | wsExTransparent | wsExNoRedirectionBitmap
	return next
}

// captureMirrorGateOpenEventName 生成绑定镜像 HWND 的门控放行命名事件名（小写十六进制，与 C++ 端逐字一致）
func captureMirrorGateOpenEventName(hwnd uintptr) string {
	return captureMirrorGateOpenEventPrefix + strconv.FormatUint(uint64(hwnd), 16)
}

// captureMirrorGateAckEventName 生成绑定镜像 HWND 的门控放行应答事件名（小写十六进制，与 C++ 端逐字一致）
func captureMirrorGateAckEventName(hwnd uintptr) string {
	return captureMirrorGateAckEventPrefix + strconv.FormatUint(uint64(hwnd), 16)
}

// captureMirrorGateLeaseMutexName 生成绑定镜像 HWND 的会话租约互斥体名（小写十六进制，与 C++ 端逐字一致）
func captureMirrorGateLeaseMutexName(hwnd uintptr) string {
	return captureMirrorGateLeaseMutexPrefix + strconv.FormatUint(uint64(hwnd), 16)
}

// shouldInvokeTaskbarDelete 决定第 N 次抑制调用（从 1 开始）是否真正执行 COM DeleteTab：
// 第 1 次立即执行，之后每隔 1 次执行一次（100ms 看门狗节拍下约 200ms 一次）
func shouldInvokeTaskbarDelete(callCount uint64) bool {
	return callCount > 0 && callCount%2 == 1
}

// #endregion
