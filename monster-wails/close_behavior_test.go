package main

import (
	"context"
	"testing"

	"monster-wails/internal/domain"
	"monster-wails/internal/types"
)

// #region 关闭按钮行为状态机测试

func TestApp_OnBeforeCloseBehavior(t *testing.T) {
	t.Run("浮窗进程直接放行", func(t *testing.T) {
		app := newTestApp(t)
		app.floatingOnly = true
		if app.onBeforeClose(context.Background()) {
			t.Error("浮窗进程关闭应直接放行")
		}
	})
	t.Run("强制退出标记直接放行", func(t *testing.T) {
		app := newTestApp(t)
		app.settings = domain.DefaultSettings()
		app.forceQuit.Store(true)
		if app.onBeforeClose(context.Background()) {
			t.Error("forceQuit 时关闭应直接放行")
		}
	})
	t.Run("记住直接关闭时放行并停止服务", func(t *testing.T) {
		app := newTestApp(t)
		app.settings = domain.DefaultSettings()
		app.settings.CloseAction = types.CloseActionQuit
		app.settings.RememberCloseAction = true
		app.stopSync = make(chan struct{})
		if app.onBeforeClose(context.Background()) {
			t.Error("记住直接关闭时应放行关闭")
		}
		select {
		case <-app.stopSync:
		default:
			t.Error("直接退出前应触发 stopServices 停止心跳")
		}
	})
	t.Run("未接管窗口钩子时记住隐藏至托盘则隐藏窗口并拦截", func(t *testing.T) {
		originalHide := hideAppWindow
		hideCalled := false
		hideAppWindow = func(context.Context) { hideCalled = true }
		defer func() { hideAppWindow = originalHide }()
		app := newTestApp(t)
		app.settings = domain.DefaultSettings()
		app.settings.CloseAction = types.CloseActionTray
		app.settings.RememberCloseAction = true
		app.ctx = context.Background()
		app.stopSync = make(chan struct{})
		if !app.onBeforeClose(context.Background()) {
			t.Error("未接管窗口钩子且记住隐藏至托盘时应拦截关闭")
		}
		if !hideCalled {
			t.Error("应调用 hideAppWindow 隐藏主窗口")
		}
		if !app.mainWindowHidden.Load() {
			t.Error("隐藏至托盘后可见性标记应为 true")
		}
		select {
		case <-app.stopSync:
			t.Error("隐藏至托盘不应停止心跳")
		default:
		}
	})
	t.Run("未记住选择时拦截且不停止心跳", func(t *testing.T) {
		originalEmit := emitCloseRequested
		emitCloseRequested = func(context.Context) {}
		defer func() { emitCloseRequested = originalEmit }()
		app := newTestApp(t)
		app.settings = domain.DefaultSettings()
		app.ctx = context.Background()
		if !app.onBeforeClose(context.Background()) {
			t.Error("未记住选择时应拦截关闭以等待前端弹窗确认")
		}
		select {
		case <-app.stopSync:
			t.Error("隐藏至托盘或弹窗询问时不应停止心跳")
		default:
		}
	})
	t.Run("macOS 接管窗口关闭后 Cmd+Q 或 Dock 退出直接放行", func(t *testing.T) {
		originalHide := hideAppWindow
		originalEmit := emitCloseRequested
		hideAppWindow = func(context.Context) { t.Error("退出应用不应隐藏窗口") }
		emitCloseRequested = func(context.Context) { t.Error("退出应用不应弹出关闭行为框") }
		defer func() {
			hideAppWindow = originalHide
			emitCloseRequested = originalEmit
		}()
		for _, remember := range []bool{false, true} {
			app := newTestApp(t)
			app.settings = domain.DefaultSettings()
			app.settings.CloseAction = types.CloseActionTray
			app.settings.RememberCloseAction = remember
			app.macWindowHooksInstalled = true
			app.stopSync = make(chan struct{})
			if app.onBeforeClose(context.Background()) {
				t.Errorf("remember=%v 时 Cmd+Q/Dock 退出应直接放行", remember)
			}
			if !app.forceQuit.Load() {
				t.Errorf("remember=%v 时退出应用应置位 forceQuit", remember)
			}
			select {
			case <-app.stopSync:
			default:
				t.Errorf("remember=%v 时退出应用应停止心跳", remember)
			}
		}
	})
}

func TestApp_HandleWindowCloseRequest(t *testing.T) {
	t.Run("记住隐藏至托盘时仅隐藏窗口", func(t *testing.T) {
		originalHide := hideAppWindow
		hideCount := 0
		hideAppWindow = func(context.Context) { hideCount++ }
		defer func() { hideAppWindow = originalHide }()
		app := newTestApp(t)
		app.ctx = context.Background()
		app.settings = domain.DefaultSettings()
		app.settings.CloseAction = types.CloseActionTray
		app.settings.RememberCloseAction = true
		app.stopSync = make(chan struct{})

		app.handleWindowCloseRequest()

		if hideCount != 1 {
			t.Errorf("隐藏窗口调用次数 = %d，期望 1", hideCount)
		}
		if app.forceQuit.Load() {
			t.Error("隐藏至托盘不应置位 forceQuit")
		}
		select {
		case <-app.stopSync:
			t.Error("隐藏至托盘不应停止心跳")
		default:
		}
	})
	t.Run("记住直接关闭时退出应用", func(t *testing.T) {
		originalHide := hideAppWindow
		originalQuit := quitApp
		quitCount := 0
		hideAppWindow = func(context.Context) { t.Error("直接关闭不应隐藏窗口") }
		app := newTestApp(t)
		app.ctx = context.Background()
		quitApp = func(ctx context.Context) {
			quitCount++
			app.onBeforeClose(ctx)
		}
		defer func() {
			hideAppWindow = originalHide
			quitApp = originalQuit
		}()
		app.settings = domain.DefaultSettings()
		app.settings.CloseAction = types.CloseActionQuit
		app.settings.RememberCloseAction = true
		app.stopSync = make(chan struct{})

		app.handleWindowCloseRequest()

		if !app.forceQuit.Load() || quitCount != 1 {
			t.Errorf("直接关闭应置位 forceQuit 并调用 quitApp 1 次，得到 forceQuit=%v quitCount=%d", app.forceQuit.Load(), quitCount)
		}
		select {
		case <-app.stopSync:
		default:
			t.Error("直接关闭应停止心跳")
		}
	})
	t.Run("未记住选择时弹出行为确认框", func(t *testing.T) {
		originalEmit := emitCloseRequested
		emitCount := 0
		emitCloseRequested = func(context.Context) { emitCount++ }
		defer func() { emitCloseRequested = originalEmit }()
		app := newTestApp(t)
		app.ctx = context.Background()
		app.settings = domain.DefaultSettings()
		app.stopSync = make(chan struct{})

		app.handleWindowCloseRequest()

		if emitCount != 1 {
			t.Errorf("弹窗事件发送次数 = %d，期望 1", emitCount)
		}
		select {
		case <-app.stopSync:
			t.Error("弹窗询问时不应停止心跳")
		default:
		}
	})
	t.Run("浮窗进程或无上下文时不处理", func(t *testing.T) {
		app := newTestApp(t)
		app.settings = domain.DefaultSettings()
		app.handleWindowCloseRequest()
		app.ctx = context.Background()
		app.floatingOnly = true
		app.handleWindowCloseRequest()
		if app.forceQuit.Load() {
			t.Error("浮窗进程关闭不应退出主应用")
		}
	})
}

func TestApp_ShowMainWindow(t *testing.T) {
	originalShow := showAppWindow
	showCount := 0
	showAppWindow = func(context.Context) { showCount++ }
	defer func() { showAppWindow = originalShow }()

	app := newTestApp(t)
	app.showMainWindow()
	if showCount != 0 {
		t.Error("上下文为空时不应调用 showAppWindow")
	}
	app.ctx = context.Background()
	app.showMainWindow()
	if showCount != 1 {
		t.Errorf("showAppWindow 调用次数 = %d，期望 1", showCount)
	}
}

func TestApp_SaveClosePreference(t *testing.T) {
	app := newTestApp(t)
	app.settings = domain.DefaultSettings()
	if err := app.saveClosePreference(types.CloseActionQuit); err != nil {
		t.Fatalf("保存关闭行为失败: %v", err)
	}
	stored, err := app.store.LoadSettings()
	if err != nil || stored == nil {
		t.Fatalf("读取设置失败: %v", err)
	}
	if stored.CloseAction != types.CloseActionQuit || !stored.RememberCloseAction {
		t.Errorf("持久化关闭行为 = (%q, %v)，期望 (quit, true)", stored.CloseAction, stored.RememberCloseAction)
	}
	if got := app.currentSettings(); got.CloseAction != types.CloseActionQuit || !got.RememberCloseAction {
		t.Errorf("内存关闭行为 = (%q, %v)，期望 (quit, true)", got.CloseAction, got.RememberCloseAction)
	}
}

// #endregion
