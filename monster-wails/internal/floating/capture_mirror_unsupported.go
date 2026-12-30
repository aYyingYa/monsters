//go:build !windows

package floating

// #region 非 Windows 平台采集镜像窗口占位实现

// ConfigureCaptureMirrorWindow 非 Windows 平台无需 Win32 离屏样式配置（跨平台编译占位）
func ConfigureCaptureMirrorWindow() error {
	return nil
}

// #endregion
