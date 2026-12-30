//go:build windows

package floating

import (
	"errors"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// #region Win32 常量、结构与系统调用

const (
	// swpNoMove 不调整窗口位置
	swpNoMove uintptr = 0x0002
	// swpNoSize 不调整窗口尺寸
	swpNoSize uintptr = 0x0001
	// swpNoZOrder 不调整窗口层级
	swpNoZOrder uintptr = 0x0004
	// swpNoActivate 不激活窗口
	swpNoActivate uintptr = 0x0010
	// swpFrameChanged 强制刷新窗口样式
	swpFrameChanged uintptr = 0x0020
	// monitorDefaultToNearest 按最近显示器返回监视器句柄
	monitorDefaultToNearest = 2
	// frameRetryDelay OnStartup 窗口尚未就绪时的重试延迟
	frameRetryDelay = 300 * time.Millisecond
)

var (
	// gwlExStyle 扩展窗口样式索引（运行期变量，避免负常量直接转 uintptr 编译溢出）
	gwlExStyle int32 = -20
	// gwlStyle 窗口样式索引
	gwlStyle int32 = -16
	// gwOwner 获取窗口所有者句柄
	gwOwner uintptr = 4
	// hwndTopMost 置顶窗口插入位置（(HWND)-1）
	hwndTopMost = ^uintptr(0)
	user32      = syscall.NewLazyDLL("user32.dll")
	// enumWindowsCallback 全局复用的窗口枚举回调（Go 运行时回调表上限 2000 且不释放，禁止每次调用新建闭包注册）
	enumWindowsCallback          = syscall.NewCallback(enumFloatingWindowsCallback)
	procEnumWindows              = user32.NewProc("EnumWindows")
	procGetWindow                = user32.NewProc("GetWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetWindowLongPtrW        = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW        = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
)

// rect Win32 RECT 结构
type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// monitorInfo Win32 MONITORINFO 结构
type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

// windowSearchContext EnumWindows 单次查找上下文（经 lParam 传入回调，不依赖闭包捕获）
type windowSearchContext struct {
	// pid 目标浮窗进程 PID
	pid uint32
	// visibleHwnd 匹配到的可见窗口句柄（找到即提前停止枚举）
	visibleHwnd uintptr
	// sizedHwnd 首个尺寸有效的兜底窗口句柄
	sizedHwnd uintptr
}

// #endregion

// #region 浮窗句柄查找与样式配置

// enumFloatingWindowsCallback 静态窗口枚举回调（非闭包函数只注册一次回调槽位，按 lParam 更新查找上下文）
func enumFloatingWindowsCallback(hwnd uintptr, lParam unsafe.Pointer) uintptr {
	if lParam == nil {
		return 1
	}
	searchContext := (*windowSearchContext)(lParam)
	var windowPID uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
	if windowPID != searchContext.pid {
		return 1
	}
	owner, _, _ := procGetWindow.Call(hwnd, gwOwner)
	if owner != 0 {
		return 1
	}
	var bounds rect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	if bounds.Right-bounds.Left <= 0 || bounds.Bottom-bounds.Top <= 0 {
		return 1
	}
	if searchContext.sizedHwnd == 0 {
		searchContext.sizedHwnd = hwnd
	}
	visible, _, _ := procIsWindowVisible.Call(hwnd)
	if visible != 0 {
		searchContext.visibleHwnd = hwnd
		return 0
	}
	return 1
}

// findFloatingWindowHandle 查找当前进程的无主浮窗句柄（按有效尺寸排除单实例 message-only 隐藏窗口）
func findFloatingWindowHandle() (uintptr, error) {
	searchContext := windowSearchContext{pid: uint32(os.Getpid())}
	_, _, _ = procEnumWindows.Call(enumWindowsCallback, uintptr(unsafe.Pointer(&searchContext)))
	runtime.KeepAlive(&searchContext)
	if searchContext.visibleHwnd != 0 {
		return searchContext.visibleHwnd, nil
	}
	if searchContext.sizedHwnd != 0 {
		return searchContext.sizedHwnd, nil
	}
	return 0, errors.New("未找到浮窗窗口句柄")
}

// SetClickThrough 设置桌面浮窗鼠标穿透（与 Electron SetIgnoreMouseEvents 同款 Win32 语义，写入后回读校验）。
// 开启时同时设置 WS_EX_LAYERED | WS_EX_TRANSPARENT（微软 Window Features 规定分层窗带 TRANSPARENT 位才忽略形状与鼠标命中，
// 单独 WS_EX_TRANSPARENT 不能跳过 WebView2 子窗口鼠标命中）；关闭时同时清除 WS_EX_TRANSPARENT 与 WS_EX_LAYERED。
// 不调 SetLayeredWindowAttributes，避免把 DirectComposition 切为传统分层位图重定向破坏逐像素透明。
// 注意：开启穿透的原浮窗自身带 LAYERED，不宜直接句柄采集（外部采集请开启「采集帧直出」读取共享内存透明帧）。
// 原生写入、刷新或回读校验失败时返回错误，供看门狗下一拍重试。
func SetClickThrough(enabled bool) error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	nextExStyle := clickThroughExStyle(exStyle, enabled)
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle), nextExStyle)
	flags := swpNoMove | swpNoSize | swpNoZOrder | swpNoActivate | swpFrameChanged
	posResult, _, _ := procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	if posResult == 0 {
		return errors.New("刷新浮窗鼠标穿透样式失败")
	}
	appliedExStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	if !clickThroughStyleApplied(appliedExStyle, nextExStyle) {
		return errors.New("浮窗鼠标穿透样式未生效")
	}
	return nil
}

// ConfigureWindow 配置浮窗进程的原生窗口行为（剥除边框去阴影，设置工具窗口样式隐藏任务栏与 Alt+Tab 图标）
func ConfigureWindow() {
	if err := applyFloatingWindowStyles(); err != nil {
		time.AfterFunc(frameRetryDelay, func() {
			_ = applyFloatingWindowStyles()
		})
	}
}

// applyFloatingWindowStyles 应用纯弹出式无边框与工具窗口扩展样式并通知 DWM/Shell 刷新
func applyFloatingWindowStyles() error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle))
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle), stripWindowFrameStyle(style))
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle), toToolWindowExStyle(exStyle))
	flags := swpNoMove | swpNoSize | swpNoZOrder | swpNoActivate | swpFrameChanged
	_, _, _ = procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	return nil
}

// #endregion

// #region 原生绝对坐标定位（绕开 Wails SetPos 工作区偏移叠加，统一 DIP 逻辑像素）

// windowDpi 读取窗口当前 DPI（不支持时回退 96）
func windowDpi(hwnd uintptr) int {
	if err := procGetDpiForWindow.Find(); err != nil {
		return defaultDpi
	}
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return defaultDpi
	}
	return int(dpi)
}

// GetWindowPosition 读取浮窗左上角相对主屏左上角的 DIP 逻辑坐标（支持多显示器负坐标）
func GetWindowPosition() (int, int, error) {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return 0, 0, err
	}
	var bounds rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	if ret == 0 {
		return 0, 0, errors.New("读取浮窗坐标失败")
	}
	dpi := windowDpi(hwnd)
	return physicalToDip(int(bounds.Left), dpi), physicalToDip(int(bounds.Top), dpi), nil
}

// SetWindowPosition 按 DIP 逻辑坐标移动浮窗（保持置顶且不抢夺焦点）
func SetWindowPosition(x, y int) error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	dpi := windowDpi(hwnd)
	physX := dipToPhysical(x, dpi)
	physY := dipToPhysical(y, dpi)
	ret, _, _ := procSetWindowPos.Call(hwnd, hwndTopMost, uintptr(physX), uintptr(physY), 0, 0, swpNoSize|swpNoActivate)
	if ret == 0 {
		return errors.New("移动浮窗失败")
	}
	return nil
}

// CenterWindow 将浮窗在最近显示器工作区内居中
func CenterWindow() error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	var bounds rect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	monitor, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	info := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ret, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ret == 0 {
		return errors.New("读取显示器工作区失败")
	}
	width := bounds.Right - bounds.Left
	height := bounds.Bottom - bounds.Top
	centerX := (info.Work.Left + info.Work.Right - width) / 2
	centerY := (info.Work.Top + info.Work.Bottom - height) / 2
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopMost, uintptr(centerX), uintptr(centerY), 0, 0, swpNoSize|swpNoActivate)
	return nil
}

// #endregion
