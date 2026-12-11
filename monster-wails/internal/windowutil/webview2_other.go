//go:build !windows

package windowutil

// #region 非 Windows 平台 WebView2 诊断空实现

// CheckWebView2Runtime 非 Windows 平台无需检测 WebView2
func CheckWebView2Runtime() (string, bool) {
	return "非 Windows 平台（系统原生 WebView）", true
}

// ListWebView2Processes 非 Windows 平台无 WebView2 进程
func ListWebView2Processes() string {
	return "非 Windows 平台"
}

// PromptInstallWebView2 非 Windows 平台无需提示安装 WebView2
func PromptInstallWebView2(_ string) {}

// #endregion
