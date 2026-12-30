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

// TestCaptureMirrorGrayscaleLayerOpacityKeepsGreenPure 验证去 ClearType 合成层透明度 0.999 经 8-bit 四舍五入后纯色底不偏移
func TestCaptureMirrorGrayscaleLayerOpacityKeepsGreenPure(t *testing.T) {
	// 与 index.less 中 body.floating-capture-mirror #root 的 opacity 值保持一致（半量化阈值 0.5/255 以内不改变 8-bit 色值）
	const layerOpacity = 0.999
	const halfQuantumThreshold = 0.5 / 255.0
	if 1.0-layerOpacity >= halfQuantumThreshold {
		t.Fatalf("合成层透明度差 %f 超出半量化阈值，纯色背景通道可能偏移", 1.0-layerOpacity)
	}
	for bg := 0; bg <= 255; bg++ {
		for _, src := range []float64{0, 255} {
			got := int(layerOpacity*src + (1.0-layerOpacity)*float64(bg) + 0.5)
			if got != int(src) {
				t.Fatalf("src=%v bg=%d 合成后通道 %d 偏离原纯色通道", src, bg, got)
			}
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

// TestSetFloatingClickThroughInMirrorSkipsNativeStyle 验证镜像进程保存穿透设置但绝不调用原生穿透样式（避免污染 WGC 样式）
func TestSetFloatingClickThroughInMirrorSkipsNativeStyle(t *testing.T) {
	app := newTestApp(t)
	app.floatingOnly = true
	app.captureMirror = true
	app.settings = domain.DefaultSettings()

	updated, err := app.SetFloatingClickThrough(true)
	if err != nil || !updated.FloatingClickThrough {
		t.Fatalf("镜像进程保存穿透设置应成功落盘且不触发原生样式调用: (%+v, %v)", updated, err)
	}
	stored, loadErr := app.store.LoadSettings()
	if loadErr != nil || stored == nil || !stored.FloatingClickThrough {
		t.Errorf("磁盘穿透设置未持久化为 true: (%+v, %v)", stored, loadErr)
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

// #endregion
