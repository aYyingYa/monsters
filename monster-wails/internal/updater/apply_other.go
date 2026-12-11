//go:build !windows && !darwin

package updater

import "fmt"

// #region 其他平台自动更新存根

// CanAutoApply 其他平台暂不支持自动替换
func CanAutoApply() bool {
	return false
}

// ApplyAndRestart 其他平台暂不支持自动替换
func ApplyAndRestart(_ string) error {
	return fmt.Errorf("当前平台不支持自动替换，请前往下载页更新")
}

// #endregion
