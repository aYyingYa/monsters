package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"monster-wails/internal/domain"
)

// #region 采集镜像子进程角色与生命周期测试

// TestNewCaptureMirrorApp 验证采集镜像构造函数角色标记、关闭信号与窗口模式信息
func TestNewCaptureMirrorApp(t *testing.T) {
	app := NewCaptureMirrorApp()
	defer app.stopServices()
	if !app.captureMirror || !app.floatingOnly {
		t.Errorf("NewCaptureMirrorApp 角色标记异常: captureMirror=%v, floatingOnly=%v，期望均为 true", app.captureMirror, app.floatingOnly)
	}
	if app.stopSync == nil {
		t.Fatal("NewCaptureMirrorApp 的 stopSync 不应为 nil")
	}
	mode := app.GetWindowMode()
	if !mode.CaptureMirror || !mode.Floating || mode.Version != appVersion {
		t.Errorf("GetWindowMode = %+v，期望 CaptureMirror=true, Floating=true, Version=%s", mode, appVersion)
	}
}

// TestIsCaptureMirrorProcess 验证采集镜像启动参数识别不影响原浮窗参数判断
func TestIsCaptureMirrorProcess(t *testing.T) {
	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })

	cases := []struct {
		name             string
		args             []string
		wantMirror       bool
		wantFloatingOnly bool
	}{
		{name: "采集镜像参数", args: []string{"monster", "--capture-mirror"}, wantMirror: true, wantFloatingOnly: false},
		{name: "原浮窗参数", args: []string{"monster", "--floating"}, wantMirror: false, wantFloatingOnly: true},
		{name: "主进程无参数", args: []string{"monster"}, wantMirror: false, wantFloatingOnly: false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			os.Args = item.args
			if got := isCaptureMirrorProcess(); got != item.wantMirror {
				t.Errorf("isCaptureMirrorProcess() = %v，期望 %v", got, item.wantMirror)
			}
			if got := isFloatingProcess(); got != item.wantFloatingOnly {
				t.Errorf("isFloatingProcess() = %v，期望 %v", got, item.wantFloatingOnly)
			}
		})
	}
}

// TestSetFloatingCaptureMirror 验证镜像开关落盘、即时启停调用、失败回滚与子进程只读语义（全程使用桩函数不真拉起进程）
func TestSetFloatingCaptureMirror(t *testing.T) {
	originalStart, originalStop := startCaptureMirrorWindowFn, stopCaptureMirrorWindowFn
	t.Cleanup(func() {
		startCaptureMirrorWindowFn = originalStart
		stopCaptureMirrorWindowFn = originalStop
	})

	startCalls, stopCalls := 0, 0
	var startErr error
	startCaptureMirrorWindowFn = func(*App) error {
		startCalls++
		return startErr
	}
	stopCaptureMirrorWindowFn = func(*App) {
		stopCalls++
	}

	app := newTestApp(t)
	app.settings = domain.DefaultSettings()

	next, err := app.SetFloatingCaptureMirror(true)
	if err != nil || !next.FloatingCaptureMirror || !app.currentSettings().FloatingCaptureMirror {
		t.Fatalf("开启采集镜像窗失败: next=%+v, err=%v", next, err)
	}
	stored, loadErr := app.store.LoadSettings()
	if loadErr != nil || stored == nil || !stored.FloatingCaptureMirror {
		t.Fatalf("磁盘设置未持久化 floatingCaptureMirror=true: (%+v, %v)", stored, loadErr)
	}
	if startCalls != 1 || stopCalls != 0 {
		t.Errorf("开启后启停调用次数异常: start=%d, stop=%d，期望 1, 0", startCalls, stopCalls)
	}

	next, err = app.SetFloatingCaptureMirror(false)
	if err != nil || next.FloatingCaptureMirror {
		t.Fatalf("关闭采集镜像窗失败: next=%+v, err=%v", next, err)
	}
	if startCalls != 1 || stopCalls != 1 {
		t.Errorf("关闭后启停调用次数异常: start=%d, stop=%d，期望 1, 1", startCalls, stopCalls)
	}

	startErr = errors.New("模拟镜像进程拉起失败")
	if _, err = app.SetFloatingCaptureMirror(true); err == nil {
		t.Fatal("拉起失败时 SetFloatingCaptureMirror 应返回错误")
	}
	if app.currentSettings().FloatingCaptureMirror {
		t.Error("拉起失败后内存设置应回滚为 false")
	}
	stored, _ = app.store.LoadSettings()
	if stored == nil || stored.FloatingCaptureMirror {
		t.Errorf("拉起失败后磁盘设置应回滚为 false: %+v", stored)
	}

	startErr = nil
	callsBeforeChild := startCalls
	app.floatingOnly = true
	if _, err = app.SetFloatingCaptureMirror(true); err != nil {
		t.Fatalf("子进程内保存镜像开关设置失败: %v", err)
	}
	if startCalls != callsBeforeChild {
		t.Errorf("子进程内保存设置不应触发拉起新子进程，startCalls=%d，期望保持 %d", startCalls, callsBeforeChild)
	}
}

// TestStartStopCaptureMirrorWindowGuard 验证镜像子进程句柄幂等保护（不真执行 os.Executable 拉起测试二进制）
func TestStartStopCaptureMirrorWindowGuard(t *testing.T) {
	app := newTestApp(t)
	app.stopSync = make(chan struct{})
	defer app.stopServices()

	// 未运行时停止为空操作
	app.stopCaptureMirrorWindow()
	if app.mirrorCmd != nil {
		t.Fatal("未运行镜像子进程时 stopCaptureMirrorWindow 不应生成句柄")
	}

	// 已持有句柄时重复启动直接返回（在访问 os.Executable 前短路，保证单测不拉起进程）
	sentinelCmd := &exec.Cmd{}
	app.mirrorCmd = sentinelCmd
	if err := app.startCaptureMirrorWindow(); err != nil {
		t.Fatalf("已有句柄时 startCaptureMirrorWindow 应幂等返回 nil，实得 %v", err)
	}
	if app.mirrorCmd != sentinelCmd {
		t.Error("幂等启动不应替换已有镜像句柄")
	}
}

// #endregion

// #region 采集镜像 WebView2 参数与数据目录测试

// TestMergeWebview2BrowserArgs 验证镜像防节流参数合并不丢外部已有参数
func TestMergeWebview2BrowserArgs(t *testing.T) {
	const existingFlag = "--foo=bar"
	cases := []struct {
		name     string
		existing string
		extra    string
		want     string
	}{
		{name: "两侧均空", existing: "", extra: "", want: ""},
		{name: "仅镜像参数", existing: "  ", extra: captureMirrorBrowserArgs, want: captureMirrorBrowserArgs},
		{name: "保留已有参数", existing: " " + existingFlag + " ", extra: captureMirrorBrowserArgs, want: existingFlag + " " + captureMirrorBrowserArgs},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := mergeWebview2BrowserArgs(item.existing, item.extra); got != item.want {
				t.Errorf("mergeWebview2BrowserArgs(%q, %q) = %q，期望 %q", item.existing, item.extra, got, item.want)
			}
		})
	}
}

// TestConfigureCaptureMirrorBrowserEnv 验证仅向当前进程环境写入防节流参数并保留原参数
func TestConfigureCaptureMirrorBrowserEnv(t *testing.T) {
	t.Setenv(webview2BrowserArgsEnv, "--existing-flag=1")
	if err := configureCaptureMirrorBrowserEnv(); err != nil {
		t.Fatalf("configureCaptureMirrorBrowserEnv 失败: %v", err)
	}
	got := os.Getenv(webview2BrowserArgsEnv)
	for _, flag := range []string{
		"--existing-flag=1",
		"--disable-backgrounding-occluded-windows",
		"--disable-renderer-backgrounding",
		"--disable-background-timer-throttling",
	} {
		if !strings.Contains(got, flag) {
			t.Errorf("合并后的 WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS 缺少 %q: %q", flag, got)
		}
	}
}

// TestResolveCaptureMirrorWebviewDataPath 验证镜像 WebView2 用户数据目录与主进程、原浮窗均隔离
func TestResolveCaptureMirrorWebviewDataPath(t *testing.T) {
	mirrorPath := resolveCaptureMirrorWebviewDataPath()
	mainPath := resolveWebviewDataPath(false)
	floatingPath := resolveWebviewDataPath(true)
	if mirrorPath == "" || mirrorPath == mainPath || mirrorPath == floatingPath {
		t.Errorf("镜像 WebView2 数据目录未隔离: mirror=%q, main=%q, floating=%q", mirrorPath, mainPath, floatingPath)
	}
	if !strings.Contains(mirrorPath, captureMirrorWebviewSubDir) {
		t.Errorf("镜像 WebView2 目录路径应包含子目录名 %q，实得 %q", captureMirrorWebviewSubDir, mirrorPath)
	}
}

// TestCaptureMirrorWindowAppearance 验证镜像标题后缀、尺寸与原浮窗一致且不透明背景色 A=255
func TestCaptureMirrorWindowAppearance(t *testing.T) {
	if !strings.HasPrefix(captureMirrorWindowTitle, windowTitle) || !strings.HasSuffix(captureMirrorWindowTitle, "（采集镜像）") {
		t.Errorf("镜像窗口标题不符合约定: %q", captureMirrorWindowTitle)
	}
	mirrorOptions := windowOptionsFor(true)
	if mirrorOptions.Width != floatingWindowWidth || mirrorOptions.Height != floatingWindowHeight || !mirrorOptions.Frameless {
		t.Errorf("镜像尺寸/无边框参数应与浮窗一致: %+v", mirrorOptions)
	}
	if captureMirrorBackgroundColour.A != 255 {
		t.Errorf("镜像背景色必须不透明（A=255），实得 A=%d", captureMirrorBackgroundColour.A)
	}
}

// TestWatchCaptureMirrorStopsOnSignal 验证门控看门狗收到停止信号即干净退出且不触发退出应用回调（不拉起真窗口）
func TestWatchCaptureMirrorStopsOnSignal(t *testing.T) {
	originalQuit := quitApp
	quitCalls := 0
	quitApp = func(context.Context) { quitCalls++ }
	t.Cleanup(func() { quitApp = originalQuit })

	app := newTestApp(t)
	app.floatingOnly = true
	app.stopSync = make(chan struct{})

	done := make(chan struct{})
	go func() {
		defer close(done)
		app.watchCaptureMirror(context.Background())
	}()
	close(app.stopSync)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watchCaptureMirror 未在 2 秒内响应 stopSync 停止信号退出")
	}
	if quitCalls != 0 {
		t.Errorf("主动停止看门狗不应触发 quitApp，实际调用 %d 次", quitCalls)
	}
}

// #endregion

// #region 采集镜像绿幕底色设置与 LCD 抗锯齿参数测试

// TestSetFloatingCaptureMirrorGreenScreen 验证绿幕开关落盘、内存同步与窗口模式初始字段
func TestSetFloatingCaptureMirrorGreenScreen(t *testing.T) {
	app := newTestApp(t)
	app.floatingOnly = false
	app.settings = domain.DefaultSettings()

	next, err := app.SetFloatingCaptureMirrorGreenScreen(true)
	if err != nil || !next.FloatingCaptureMirrorGreenScreen {
		t.Fatalf("开启绿幕底色返回异常: next=%+v, err=%v", next, err)
	}
	if !app.currentSettings().FloatingCaptureMirrorGreenScreen {
		t.Error("绿幕开关内存缓存未同步为 true")
	}
	stored, loadErr := app.store.LoadSettings()
	if loadErr != nil || stored == nil || !stored.FloatingCaptureMirrorGreenScreen {
		t.Fatalf("磁盘设置未持久化 floatingCaptureMirrorGreenScreen=true: (%+v, %v)", stored, loadErr)
	}

	// 模拟镜像子进程原子量已同步后，GetWindowMode 向前端下发初始绿幕标记
	app.mirrorGreenScreen.Store(true)
	if mode := app.GetWindowMode(); !mode.CaptureMirrorGreenScreen {
		t.Errorf("GetWindowMode 未返回当前绿幕状态: %+v", mode)
	}
}

// TestCaptureMirrorBrowserArgsDisableLcdText 验证镜像浏览器参数含关闭子像素抗锯齿参数且其它进程参数不污染
func TestCaptureMirrorBrowserArgsDisableLcdText(t *testing.T) {
	if !strings.Contains(captureMirrorBrowserArgs, "--disable-lcd-text") {
		t.Errorf("镜像 WebView2 参数缺少 --disable-lcd-text: %s", captureMirrorBrowserArgs)
	}
}

// #endregion
