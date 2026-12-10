//go:build windows

package windowutil

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

// #region Win32 常量与系统调用

const (
	// swRestore 还原最小化窗口并激活
	swRestore = 9
	// swpShowWindow 显示窗口标志
	swpShowWindow = 0x0040
	// mainWindowInitX 主窗口强制归位初始横坐标
	mainWindowInitX = 100
	// mainWindowInitY 主窗口强制归位初始纵坐标
	mainWindowInitY = 100
	// mainWindowDefaultWidth 主窗口默认宽度
	mainWindowDefaultWidth = 1100
	// mainWindowDefaultHeight 主窗口默认高度
	mainWindowDefaultHeight = 800
)

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	procEnumWindows        = user32.NewProc("EnumWindows")
	procGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
	procGetWindowRect      = user32.NewProc("GetWindowRect")
	procIsIconic           = user32.NewProc("IsIconic")
	procShowWindow         = user32.NewProc("ShowWindow")
	procSetWindowPos       = user32.NewProc("SetWindowPos")
	procSetForeground      = user32.NewProc("SetForegroundWindow")
)

// rect Win32 RECT 结构
type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// #endregion

// #region Windows 主窗口可见性诊断与归位

// DescribeMainWindow 读取当前进程主窗口的位置与可见状态（诊断用）
func DescribeMainWindow() string {
	hwnd, err := findProcessMainWindow()
	if err != nil {
		return err.Error()
	}
	return readWindowState(hwnd)
}

// EnsureMainWindowVisible 检查当前进程主窗口的位置与可见性；若最小化或完全处于屏幕外则强制归位并置前
func EnsureMainWindowVisible() (string, error) {
	hwnd, err := findProcessMainWindow()
	if err != nil {
		return "", err
	}
	before := readWindowState(hwnd)
	minimised, _, _ := procIsIconic.Call(hwnd)
	_, _, _ = procShowWindow.Call(hwnd, swRestore)
	// 无论之前坐标如何，统一移回主屏 (100, 100) 并恢复默认尺寸，排除多显示器 DPI 导致的离屏问题
	_, _, _ = procSetWindowPos.Call(
		hwnd,
		0,
		mainWindowInitX,
		mainWindowInitY,
		mainWindowDefaultWidth,
		mainWindowDefaultHeight,
		swpShowWindow,
	)
	_, _, _ = procSetForeground.Call(hwnd)
	after := readWindowState(hwnd)
	return fmt.Sprintf("minimised=%v before=%s after=%s", minimised != 0, before, after), nil
}

// findProcessMainWindow 查找当前进程带标题栏的可见顶层窗口句柄
func findProcessMainWindow() (uintptr, error) {
	currentPID := uint32(os.Getpid())
	var found uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var windowPID uint32
		_, _, _ = procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
		if windowPID != currentPID {
			return 1
		}
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible != 0 {
			found = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(callback, 0)
	if found == 0 {
		return 0, fmt.Errorf("未找到当前进程可见主窗口")
	}
	return found, nil
}

// readWindowState 读取窗口位置与可见状态描述
func readWindowState(hwnd uintptr) string {
	var r rect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	visible, _, _ := procIsWindowVisible.Call(hwnd)
	return fmt.Sprintf("rect=(%d,%d)-(%d,%d) visible=%v", r.Left, r.Top, r.Right, r.Bottom, visible != 0)
}

// #endregion
