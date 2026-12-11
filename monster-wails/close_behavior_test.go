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
