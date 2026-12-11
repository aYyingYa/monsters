//go:build windows

package windowutil

import (
	"errors"

	"golang.org/x/sys/windows"
)

// #region Windows 进程存活检测

const (
	// stillActive 进程仍在运行的退出码占位值
	stillActive = 259
)

// IsProcessAlive 检测指定 PID 的进程是否仍在运行（用于浮窗快速感知主进程被任务管理器强杀）
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		// 无权限打开说明进程存在但受系统保护；参数无效说明进程已退出
		return !errors.Is(err, windows.ERROR_INVALID_PARAMETER)
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	var exitCode uint32
	if err := windows.GetExitCodeProcess(handle, &exitCode); err != nil {
		return true
	}
	return exitCode == stillActive
}

// #endregion
