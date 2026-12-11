//go:build !windows && !darwin

package tray

import "errors"

// #region 未支持平台兜底

// startPlatform 当前平台不支持系统托盘
func startPlatform(_ []byte, _, _ func()) error {
	return errors.New("当前平台暂不支持系统托盘")
}

// stopPlatform 当前平台无需清理托盘
func stopPlatform() {}

// #endregion
