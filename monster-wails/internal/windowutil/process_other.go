//go:build !windows

package windowutil

import (
	"errors"
	"syscall"
)

// #region Unix 进程存活检测

// IsProcessAlive 通过信号 0 检测指定 PID 的进程是否存在（用于浮窗快速感知主进程退出）
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// #endregion
