//go:build windows

package floating

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

// #region Win32 常量与系统调用

const (
	// wsExLayered 分层窗口样式（鼠标穿透前置条件）
	wsExLayered uintptr = 0x00080000
	// wsExTransparent 鼠标穿透样式
	wsExTransparent uintptr = 0x00000020
	// swpNoMove 不调整窗口位置
	swpNoMove uintptr = 0x0002
	// swpNoSize 不调整窗口尺寸
	swpNoSize uintptr = 0x0001
	// swpNoZOrder 不调整窗口层级
	swpNoZOrder uintptr = 0x0004
	// swpFrameChanged 强制刷新窗口样式
	swpFrameChanged uintptr = 0x0020
)

var (
	// gwlExStyle 扩展窗口样式索引（运行期变量，避免负常量直接转 uintptr 编译溢出）
	gwlExStyle                   int32 = -20
	user32                             = syscall.NewLazyDLL("user32.dll")
	procEnumWindows                    = user32.NewProc("EnumWindows")
	procGetWindowThreadProcessId       = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible                = user32.NewProc("IsWindowVisible")
	procGetWindowLongPtrW              = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW              = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos                   = user32.NewProc("SetWindowPos")
)

// #endregion

// #region Windows 浮窗原生能力

// findVisibleWindowHandle 查找当前进程可见主窗口句柄
func findVisibleWindowHandle() (uintptr, error) {
	currentPID := uint32(os.Getpid())
	var found uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var windowPID uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&windowPID)))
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
		return 0, errors.New("未找到浮窗窗口句柄")
	}
	return found, nil
}

// SetClickThrough 设置浮窗鼠标穿透（切换 WS_EX_TRANSPARENT 扩展样式）
func SetClickThrough(enabled bool) error {
	hwnd, err := findVisibleWindowHandle()
	if err != nil {
		return err
	}
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle))
	next := exStyle | wsExLayered
	if enabled {
		next |= wsExTransparent
	} else {
		next &^= wsExTransparent
	}
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, uintptr(gwlExStyle), next)
	// 通知窗口样式已变更，确保穿透立即生效或解除
	flags := swpNoMove | swpNoSize | swpNoZOrder | swpFrameChanged
	_, _, _ = procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, flags)
	return nil
}

// ConfigureWindow 配置浮窗进程的原生窗口行为（Windows 无需额外配置）
func ConfigureWindow() {}

// #endregion
