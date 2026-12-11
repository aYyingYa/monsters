//go:build windows

package windowutil

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// #region WebView2 运行时预检与进程诊断（消除 wails.Run 内 Embed 静默卡死/退出盲区）

const (
	// webView2DownloadURL 微软 WebView2 运行时官方下载页
	webView2DownloadURL = "https://developer.microsoft.com/zh-cn/microsoft-edge/webview2/"
	// mbOKCancel 确认/取消按钮
	mbOKCancel = 0x00000001
	// mbIconWarning 警告图标
	mbIconWarning = 0x00000030
	// idOK 用户点击确定
	idOK = 1
	// swShowNormal 正常显示窗口
	swShowNormal = 1
	// th32csSnapProcess 进程快照标志
	th32csSnapProcess = 0x00000002
	// maxWebView2PIDs 日志最多记录的 WebView2 进程数
	maxWebView2PIDs = 20
)

var (
	shell32DLL        = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32DLL.NewProc("ShellExecuteW")
)

// CheckWebView2Runtime 检测系统 WebView2 运行时版本（与 go-webview2 内部注册表+DLL 检测同源）
func CheckWebView2Runtime() (string, bool) {
	version, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil {
		return fmt.Sprintf("检测异常: %v", err), false
	}
	if version == "" {
		return "未安装 Microsoft Edge WebView2 Runtime", false
	}
	return fmt.Sprintf("已安装版本 %s", version), true
}

// ListWebView2Processes 枚举当前运行中的 msedgewebview2.exe 进程 PID（诊断环境创建卡死或僵尸进程占用目录锁）
func ListWebView2Processes() string {
	snapshot, err := windows.CreateToolhelp32Snapshot(th32csSnapProcess, 0)
	if err != nil {
		return fmt.Sprintf("枚举失败: %v", err)
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return "无运行中的 WebView2 进程"
	}
	pids := make([]uint32, 0, maxWebView2PIDs)
	for {
		name := windows.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(name, "msedgewebview2.exe") && len(pids) < maxWebView2PIDs {
			pids = append(pids, entry.ProcessID)
		}
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			break
		}
	}
	if len(pids) == 0 {
		return "无运行中的 WebView2 进程"
	}
	return fmt.Sprintf("运行中 PID=%v", pids)
}

// PromptInstallWebView2 弹出系统提示框引导用户安装 WebView2 运行时（替代静默黑屏/闪退）
func PromptInstallWebView2(status string) {
	text := fmt.Sprintf("Monster 启动失败：%s。\n\nMonster 界面依赖 Microsoft Edge WebView2 运行时。\n点击「确定」打开微软官方下载页，安装完成后重新启动 Monster。", status)
	title := "Monster 缺少 WebView2 运行时"
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	ret, _ := windows.MessageBox(0, textPtr, titlePtr, mbOKCancel|mbIconWarning)
	if ret == idOK {
		urlPtr, _ := windows.UTF16PtrFromString(webView2DownloadURL)
		openPtr, _ := windows.UTF16PtrFromString("open")
		_, _, _ = procShellExecuteW.Call(
			0,
			uintptr(unsafe.Pointer(openPtr)),
			uintptr(unsafe.Pointer(urlPtr)),
			0,
			0,
			swShowNormal,
		)
	}
}

// #endregion
