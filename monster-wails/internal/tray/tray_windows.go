//go:build windows

package tray

import (
	"errors"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// #region Win32 常量与结构体

const (
	// trayWindowClass 托盘隐藏消息窗口类名
	trayWindowClass = "MonsterTrayMessageWindow"
	// trayIconID 托盘图标标识
	trayIconID = 1
	// trayCallbackMessage 托盘图标回调消息（WM_APP + 1）
	trayCallbackMessage = 0x8001
	// nimAdd 添加托盘图标
	nimAdd = 0
	// nimDelete 删除托盘图标
	nimDelete = 2
	// nifMessage 启用回调消息
	nifMessage = 0x1
	// nifIcon 启用图标
	nifIcon = 0x2
	// nifTip 启用悬浮提示
	nifTip = 0x4
	// wmLButtonUp 鼠标左键抬起
	wmLButtonUp = 0x0202
	// wmLButtonDblClk 鼠标左键双击
	wmLButtonDblClk = 0x0203
	// wmRButtonUp 鼠标右键抬起
	wmRButtonUp = 0x0205
	// wmClose 关闭窗口消息
	wmClose = 0x0010
	// wmNull 空消息（用于菜单关闭后刷新前台状态）
	wmNull = 0x0000
	// mfString 字符串菜单项
	mfString = 0x0000
	// tpmReturnCmd 返回菜单命令 ID
	tpmReturnCmd = 0x0100
	// tpmRightButton 允许右键选择菜单
	tpmRightButton = 0x0002
	// tpmNoNotify 不发送 WM_COMMAND，由 TrackPopupMenu 直接返回
	tpmNoNotify = 0x0080
	// cmdShowMain 菜单命令：显示主窗口
	cmdShowMain = 1
	// cmdQuitApp 菜单命令：退出应用
	cmdQuitApp = 2
	// iconSmallSize 小图标尺寸索引
	iconSmallSize = 1
)

var (
	user32Tray              = syscall.NewLazyDLL("user32.dll")
	shell32Tray             = syscall.NewLazyDLL("shell32.dll")
	kernel32Tray            = syscall.NewLazyDLL("kernel32.dll")
	procRegisterClassExW    = user32Tray.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32Tray.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32Tray.NewProc("DefWindowProcW")
	procGetMessageW         = user32Tray.NewProc("GetMessageW")
	procTranslateMessage    = user32Tray.NewProc("TranslateMessage")
	procDispatchMessageW    = user32Tray.NewProc("DispatchMessageW")
	procPostMessageW        = user32Tray.NewProc("PostMessageW")
	procPostQuitMessage     = user32Tray.NewProc("PostQuitMessage")
	procCreatePopupMenu     = user32Tray.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32Tray.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32Tray.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32Tray.NewProc("DestroyMenu")
	procGetCursorPos        = user32Tray.NewProc("GetCursorPos")
	procSetForegroundWindow = user32Tray.NewProc("SetForegroundWindow")
	procDestroyWindow       = user32Tray.NewProc("DestroyWindow")
	procExtractIconExW      = shell32Tray.NewProc("ExtractIconExW")
	procShellNotifyIconW    = shell32Tray.NewProc("Shell_NotifyIconW")
	procGetModuleHandleW    = kernel32Tray.NewProc("GetModuleHandleW")
)

// point Win32 POINT 结构
type point struct {
	X int32
	Y int32
}

// wndClassExW Win32 WNDCLASSEXW 结构
type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

// msgWin32 Win32 MSG 结构
type msgWin32 struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

// notifyIconDataW Win32 NOTIFYICONDATAW 结构（x64 为 976 字节）
type notifyIconDataW struct {
	Size             uint32
	Hwnd             uintptr
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GuidItem         [16]byte
	BalloonIcon      uintptr
}

// #endregion

// #region Windows 原生托盘实现

var (
	// trayWndProcPtr 窗口过程回调指针（保持引用防止 GC）
	trayWndProcPtr = syscall.NewCallback(trayWndProc)
	// trayStateMu 托盘窗口状态互斥锁
	trayStateMu sync.Mutex
	// trayHwnd 托盘消息窗口句柄
	trayHwnd uintptr
	// trayIconHandle 托盘图标句柄
	trayIconHandle uintptr
)

// startPlatform 启动 Windows 系统托盘（独立线程运行消息循环）
func startPlatform(_ []byte, onShow, onQuit func()) error {
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hwnd, err := createTrayWindow(onShow, onQuit)
		if err != nil {
			ready <- err
			return
		}
		ready <- nil
		runTrayMessageLoop(hwnd)
	}()
	return <-ready
}

// stopPlatform 停止 Windows 系统托盘并清理图标
func stopPlatform() {
	trayStateMu.Lock()
	hwnd := trayHwnd
	trayStateMu.Unlock()
	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
}

// createTrayWindow 注册隐藏窗口类、创建消息窗口并挂载托盘图标
func createTrayWindow(onShow, onQuit func()) (uintptr, error) {
	instance, _, _ := procGetModuleHandleW.Call(0)
	className, err := syscall.UTF16PtrFromString(trayWindowClass)
	if err != nil {
		return 0, err
	}
	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   trayWndProcPtr,
		Instance:  instance,
		ClassName: className,
	}
	atom, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return 0, errors.New("注册托盘窗口类失败")
	}
	hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		return 0, errors.New("创建托盘消息窗口失败")
	}
	if err := addTrayIcon(hwnd); err != nil {
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0, err
	}
	trayStateMu.Lock()
	trayHwnd = hwnd
	trayStateMu.Unlock()
	setTrayCallbacks(onShow, onQuit)
	return hwnd, nil
}

// addTrayIcon 从当前可执行文件提取图标并注册到系统通知区域
func addTrayIcon(hwnd uintptr) error {
	exePath, err := syscall.UTF16PtrFromString(mustExecutablePath())
	if err != nil {
		return err
	}
	var hIcon uintptr
	ret, _, _ := procExtractIconExW.Call(uintptr(unsafe.Pointer(exePath)), 0, 0, uintptr(unsafe.Pointer(&hIcon)), iconSmallSize)
	if ret == 0 || hIcon == 0 {
		return errors.New("提取应用托盘图标失败")
	}
	tip, err := syscall.UTF16FromString("Monster 怪物计数器")
	if err != nil {
		return err
	}
	nid := notifyIconDataW{
		Size:            uint32(unsafe.Sizeof(notifyIconDataW{})),
		Hwnd:            hwnd,
		ID:              trayIconID,
		Flags:           nifMessage | nifIcon | nifTip,
		CallbackMessage: trayCallbackMessage,
		Icon:            hIcon,
	}
	copy(nid.Tip[:], tip)
	ret, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	if ret == 0 {
		return errors.New("注册系统托盘图标失败")
	}
	trayStateMu.Lock()
	trayIconHandle = hIcon
	trayStateMu.Unlock()
	return nil
}

// runTrayMessageLoop 运行托盘窗口消息循环（托盘回调在窗口过程中分发）
func runTrayMessageLoop(hwnd uintptr) {
	var msg msgWin32
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 || int32(ret) == -1 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	removeTrayIcon(hwnd)
}

// removeTrayIcon 从系统通知区域移除托盘图标
func removeTrayIcon(hwnd uintptr) {
	nid := notifyIconDataW{
		Size: uint32(unsafe.Sizeof(notifyIconDataW{})),
		Hwnd: hwnd,
		ID:   trayIconID,
	}
	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	trayStateMu.Lock()
	trayHwnd = 0
	trayStateMu.Unlock()
}

// trayWndProc 托盘隐藏窗口过程：处理左键唤起、右键菜单与关闭清理
func trayWndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if message == trayCallbackMessage {
		handleTrayCallback(hwnd, lParam)
		return 0
	}
	if message == wmClose {
		_, _, _ = procDestroyWindow.Call(hwnd)
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

// #endregion
