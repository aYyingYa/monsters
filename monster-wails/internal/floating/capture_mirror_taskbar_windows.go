//go:build windows

package floating

import (
	"errors"
	"syscall"
	"unsafe"
)

// #region Windows COM ITaskbarList 常量、GUID 与 ole32 调用

const (
	// coInitApartmentThreaded COM 单线程套间初始化标志（COINIT_APARTMENTTHREADED=0x2）
	coInitApartmentThreaded = 0x2
	// coInitDisableOle1Dde 禁用 OLE1 DDE 初始化标志（COINIT_DISABLE_OLE1DDE=0x4）
	coInitDisableOle1Dde = 0x4
	// clsCtxInprocServer 进程内 COM 服务器类上下文（CLSCTX_INPROC_SERVER=1）
	clsCtxInprocServer = 1
	// taskbarVtableReleaseIndex IUnknown::Release 在 vtable 中的索引
	taskbarVtableReleaseIndex = 2
	// taskbarVtableHrInitIndex ITaskbarList::HrInit 在 vtable 中的索引
	taskbarVtableHrInitIndex = 3
	// taskbarVtableDeleteTabIndex ITaskbarList::DeleteTab 在 vtable 中的索引
	taskbarVtableDeleteTabIndex = 5
	// taskbarVtableLen vtable 数组长度（覆盖到 DeleteTab 之后足够即可）
	taskbarVtableLen = 8
)

// comGuid Windows COM 128 位 GUID 内存布局（与 ole32 二进制结构严格对齐）
type comGuid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

var (
	// clsidTaskbarList CLSID_TaskbarList = {56FDF344-FD6D-11D0-958A-006097C9A090}
	clsidTaskbarList = comGuid{0x56fdf344, 0xfd6d, 0x11d0, [8]byte{0x95, 0x8a, 0x00, 0x60, 0x97, 0xc9, 0xa0, 0x90}}
	// iidITaskbarList IID_ITaskbarList = {56FDF342-FD6D-11D0-958A-006097C9A090}
	iidITaskbarList = comGuid{0x56fdf342, 0xfd6d, 0x11d0, [8]byte{0x95, 0x8a, 0x00, 0x60, 0x97, 0xc9, 0xa0, 0x90}}
)

var (
	// mirrorOle32 ole32.dll 延迟加载句柄（COM 初始化与对象创建）
	mirrorOle32          = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx   = mirrorOle32.NewProc("CoInitializeEx")
	procCoUninitialize   = mirrorOle32.NewProc("CoUninitialize")
	procCoCreateInstance = mirrorOle32.NewProc("CoCreateInstance")
)

// #endregion

// #region ITaskbarList 任务栏按钮隐藏（只调 Shell 接口，不改窗口样式不触发 WGC Closed）

// callTaskbarMethod 通过 vtable 调用 ITaskbarList 实例方法（自动传入 this 指针，其余参数按位置透传）
func callTaskbarMethod(obj unsafe.Pointer, vtableIndex int, args ...uintptr) uintptr {
	if obj == nil {
		return 1
	}
	// COM 对象首字段是 vtable 指针（unsafe.Pointer 读出后仍保持指针类型，不做 uintptr 往返）
	vtableAddr := *(*unsafe.Pointer)(obj)
	vtable := (*[taskbarVtableLen]uintptr)(vtableAddr)
	callArgs := make([]uintptr, 0, len(args)+1)
	callArgs = append(callArgs, uintptr(obj))
	callArgs = append(callArgs, args...)
	hr, _, _ := syscall.SyscallN(vtable[vtableIndex], callArgs...)
	return hr
}

// ensureTaskbarList 在当前已锁定 OS 线程上初始化 STA COM 并缓存 ITaskbarList 实例（幂等）
func (g *CaptureMirrorGate) ensureTaskbarList() error {
	if g == nil {
		return errors.New("镜像门控为空")
	}
	if g.taskbarObj != nil {
		return nil
	}
	if !g.comInitialized {
		hr, _, _ := procCoInitializeEx.Call(0, coInitApartmentThreaded|coInitDisableOle1Dde)
		// S_OK(0) 与 S_FALSE(1) 均表示本线程 COM 初始化成功，退出时均需配对 CoUninitialize
		if hr != 0 && hr != 1 {
			return errors.New("门控看门狗线程 COM 初始化失败")
		}
		g.comInitialized = true
	}

	var obj unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidTaskbarList)),
		0,
		clsCtxInprocServer,
		uintptr(unsafe.Pointer(&iidITaskbarList)),
		uintptr(unsafe.Pointer(&obj)),
	)
	if hr != 0 || obj == nil {
		return errors.New("创建 ITaskbarList COM 实例失败")
	}
	if initHr := callTaskbarMethod(obj, taskbarVtableHrInitIndex); initHr != 0 {
		callTaskbarMethod(obj, taskbarVtableReleaseIndex)
		return errors.New("ITaskbarList HrInit 失败")
	}
	g.taskbarObj = obj
	return nil
}

// SuppressTaskbarButton 仅删除当前镜像窗口的任务栏按钮（不动 GWL_EXSTYLE / SetWindowPos，不触发 WGC Closed）。
// 首次调用立即执行，后续每 2 次调用执行一次（100ms 节拍下约 200ms 一次，防止 Shell 在窗口事件后重挂按钮）。
// 必须在已 LockOSThread 的同一线程调用（由 watchCaptureMirror 保证）。
func (g *CaptureMirrorGate) SuppressTaskbarButton() error {
	if g == nil || g.hwnd == 0 {
		return nil
	}
	g.suppressCalls++
	if !shouldInvokeTaskbarDelete(g.suppressCalls) {
		return nil
	}
	if err := g.ensureTaskbarList(); err != nil {
		return err
	}
	if hr := callTaskbarMethod(g.taskbarObj, taskbarVtableDeleteTabIndex, g.hwnd); hr != 0 {
		return errors.New("ITaskbarList DeleteTab 调用失败")
	}
	return nil
}

// releaseTaskbarList 释放 COM 接口引用并配对 CoUninitialize（须在创建它的同一锁定 OS 线程调用）
func (g *CaptureMirrorGate) releaseTaskbarList() {
	if g == nil {
		return
	}
	if g.taskbarObj != nil {
		callTaskbarMethod(g.taskbarObj, taskbarVtableReleaseIndex)
		g.taskbarObj = nil
	}
	if g.comInitialized {
		procCoUninitialize.Call()
		g.comInitialized = false
	}
}

// #endregion
