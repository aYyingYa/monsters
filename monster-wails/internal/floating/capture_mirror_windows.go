//go:build windows

package floating

import (
	"errors"
	"syscall"
	"unsafe"
)

// #region 采集镜像门控命名事件内核系统调用

const (
	// mirrorEventManualReset 手工重置事件标志（bManualReset=TRUE）
	mirrorEventManualReset uintptr = 1
	// mirrorEventInitialState 事件初始无信号标志（bInitialState=FALSE）
	mirrorEventInitialState uintptr = 0
	// mirrorWaitObject0 WaitForSingleObject 返回对象已触发常量（WAIT_OBJECT_0=0）
	mirrorWaitObject0 uintptr = 0
)

var (
	// mirrorKernel32 kernel32.dll 延迟加载句柄（用于命名事件握手）
	mirrorKernel32          = syscall.NewLazyDLL("kernel32.dll")
	procCreateEventW        = mirrorKernel32.NewProc("CreateEventW")
	procWaitForSingleObject = mirrorKernel32.NewProc("WaitForSingleObject")
	procSetEvent            = mirrorKernel32.NewProc("SetEvent")
	procResetEvent          = mirrorKernel32.NewProc("ResetEvent")
	procCloseHandle         = mirrorKernel32.NewProc("CloseHandle")
)

// CaptureMirrorGate 采集镜像门控命名事件句柄集（仅由门控看门狗单 goroutine 持有与关闭，方法均容忍 nil 接收者）
type CaptureMirrorGate struct {
	// hwnd 绑定的镜像窗口句柄（用于窗口句柄重建后自动重建事件名绑定）
	hwnd uintptr
	// openEvent 门控放行事件句柄（GameCast 建项前置位、建项后立即复位）
	openEvent uintptr
	// ackEvent 门控放行应答事件句柄（Monster 确认放行样式回读生效后置位）
	ackEvent uintptr
}

// #endregion

// #region 门控事件句柄生命周期与信号读写

// createMirrorManualResetEvent 按名称创建或打开一个手工重置、初始无信号的内核事件
func createMirrorManualResetEvent(name string) (uintptr, error) {
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	handle, _, callErr := procCreateEventW.Call(
		0,
		mirrorEventManualReset,
		mirrorEventInitialState,
		uintptr(unsafe.Pointer(namePtr)),
	)
	if handle == 0 {
		if callErr != nil {
			return 0, callErr
		}
		return 0, errors.New("创建采集镜像门控命名事件失败")
	}
	return handle, nil
}

// EnsureCaptureMirrorGate 确保门控事件绑定到当前镜像主窗口句柄（窗口句柄未变且事件已建则复用，变化时关旧建新）
func EnsureCaptureMirrorGate(current *CaptureMirrorGate) (*CaptureMirrorGate, error) {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return current, err
	}
	if current != nil && current.hwnd == hwnd && current.openEvent != 0 && current.ackEvent != 0 {
		return current, nil
	}

	openEvent, err := createMirrorManualResetEvent(captureMirrorGateOpenEventName(hwnd))
	if err != nil {
		return current, err
	}
	ackEvent, err := createMirrorManualResetEvent(captureMirrorGateAckEventName(hwnd))
	if err != nil {
		_, _, _ = procCloseHandle.Call(openEvent)
		return current, err
	}

	if current != nil {
		current.Close()
	}
	return &CaptureMirrorGate{hwnd: hwnd, openEvent: openEvent, ackEvent: ackEvent}, nil
}

// IsOpen 非阻塞探测消费端是否已置位门控放行事件
func (g *CaptureMirrorGate) IsOpen() bool {
	if g == nil || g.openEvent == 0 {
		return false
	}
	ret, _, _ := procWaitForSingleObject.Call(g.openEvent, 0)
	return ret == mirrorWaitObject0
}

// AckOpen 在放行样式回读确认生效后向消费端发送允许建项应答信号
func (g *CaptureMirrorGate) AckOpen() {
	if g == nil || g.ackEvent == 0 {
		return
	}
	_, _, _ = procSetEvent.Call(g.ackEvent)
}

// ResetAck 复位门控应答信号（门关闭态调用，确保下次建项握手必须拿到本次新确认）
func (g *CaptureMirrorGate) ResetAck() {
	if g == nil || g.ackEvent == 0 {
		return
	}
	_, _, _ = procResetEvent.Call(g.ackEvent)
}

// CloseGateSignal 主动复位门控放行事件（消费端异常强杀未关门导致超过最长开门时限时由看门狗兜底收回）
func (g *CaptureMirrorGate) CloseGateSignal() {
	if g == nil || g.openEvent == 0 {
		return
	}
	_, _, _ = procResetEvent.Call(g.openEvent)
}

// Close 关闭门控事件句柄并清零（幂等，可安全重复调用）
func (g *CaptureMirrorGate) Close() {
	if g == nil {
		return
	}
	if g.openEvent != 0 {
		_, _, _ = procCloseHandle.Call(g.openEvent)
		g.openEvent = 0
	}
	if g.ackEvent != 0 {
		_, _, _ = procCloseHandle.Call(g.ackEvent)
		g.ackEvent = 0
	}
	g.hwnd = 0
}

// #endregion

// #region 采集镜像窗口原生样式与位置双态同步

// ConfigureCaptureMirrorWindow 按门控状态幂等配置镜像窗（gateOpen=true 放行 WGC 建项，false 恢复隐藏态）。
// 两种状态位置均固定在零像素完全离屏坐标 (-10000, -10000)，既不向任何扩展屏副屏漏出像素，也不因门控切换改变窗口矩形；
// 幂等设计：样式与位置未偏离时不重复写原生接口。
func ConfigureCaptureMirrorWindow(gateOpen bool) error {
	hwnd, err := findFloatingWindowHandle()
	if err != nil {
		return err
	}
	var bounds rect
	ret, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
	if ret == 0 {
		return errors.New("读取采集镜像窗口矩形失败")
	}
	// 使用物理像素宽高而非 DIP 常量，防止 125%/150% 缩放下窗口尺寸被拉伸变形
	width := int(bounds.Right - bounds.Left)
	height := int(bounds.Bottom - bounds.Top)
	if width <= 0 || height <= 0 {
		return errors.New("采集镜像窗口尺寸尚未就绪")
	}

	style, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle))
	nextStyle := captureMirrorStyle(style)
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	var nextExStyle uintptr
	if gateOpen {
		nextExStyle = captureMirrorWgcReadyExStyle(exStyle)
	} else {
		nextExStyle = captureMirrorHiddenExStyle(exStyle)
	}

	styleChanged := nextStyle != style || nextExStyle != exStyle
	if nextStyle != style {
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlStyle), nextStyle)
	}
	if nextExStyle != exStyle {
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle), nextExStyle)
	}

	offscreenX := int(CaptureMirrorOffscreenX)
	offscreenY := int(CaptureMirrorOffscreenY)
	positionChanged := int(bounds.Left) != offscreenX || int(bounds.Top) != offscreenY
	if styleChanged || positionChanged {
		flags := uintptr(swpNoZOrder | swpNoActivate | swpFrameChanged)
		posResult, _, _ := procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(offscreenX),
			uintptr(offscreenY),
			uintptr(width),
			uintptr(height),
			flags,
		)
		if posResult == 0 {
			return errors.New("移动采集镜像窗口到零像素离屏坐标失败")
		}
	}

	if gateOpen {
		// 放行态必须回读确认 TOOLWINDOW、LAYERED、NOREDIRBITMAP 均已清除，消费端收到 Ack 后建项才不会被拒绝
		appliedExStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
		if appliedExStyle&(wsExToolWindow|wsExLayered|wsExNoRedirectionBitmap) != 0 {
			return errors.New("采集镜像窗口放行样式回读未生效")
		}
	}
	return nil
}

// #endregion
