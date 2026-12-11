//go:build !darwin

package windowutil

// #region 非 macOS 平台窗口钩子存根

// InstallMainWindowHooks 非 macOS 平台无需接管窗口关闭钩子（由 Wails OnBeforeClose 统一处理）
func InstallMainWindowHooks(_, _ func()) bool {
	return false
}

// #endregion
