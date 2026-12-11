//go:build !windows && !darwin

package windowutil

// #region 非 Windows 平台窗口归位（由 Wails Runtime 处理）

// DescribeMainWindow 非 Windows 平台无原生诊断
func DescribeMainWindow() string {
	return "unsupported platform"
}

// EnsureMainWindowVisible 非 Windows 平台无需原生归位
func EnsureMainWindowVisible() (string, error) {
	return "unsupported platform", nil
}

// #endregion
