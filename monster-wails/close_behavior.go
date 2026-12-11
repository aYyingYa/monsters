package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/tray"
	"monster-wails/internal/types"
)

// #region 关闭行为事件常量

const (
	// eventCloseRequested 请求前端弹出关闭行为确认框的事件名
	eventCloseRequested = "app:close-requested"
)

// emitCloseRequested 发送关闭确认请求事件（提取为包级变量便于单测替换）
var emitCloseRequested = func(ctx context.Context) {
	runtime.EventsEmit(ctx, eventCloseRequested)
}

// #endregion

// #region 关闭按钮行为与系统托盘编排

// startTray 启动主进程系统托盘（左键/菜单显示主窗口，菜单退出应用）
func (a *App) startTray() {
	if err := tray.Start(a.showMainWindow, a.quitApplication); err != nil {
		logStartup("startTray err: %v", err)
	}
}

// showMainWindow 从托盘恢复并聚焦主窗口
func (a *App) showMainWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowShow(a.ctx)
	a.focusMainWindow()
}

// quitApplication 标记强制退出并结束应用（供托盘退出菜单与前端确认退出调用）
func (a *App) quitApplication() {
	a.forceQuit.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// HideMainWindow 隐藏主窗口至托盘（remember=true 时记住「隐藏至托盘」选择）
func (a *App) HideMainWindow(remember bool) error {
	if remember {
		if err := a.saveClosePreference(types.CloseActionTray); err != nil {
			return err
		}
	}
	if a.ctx != nil {
		runtime.WindowHide(a.ctx)
	}
	return nil
}

// ConfirmQuit 确认直接退出应用（remember=true 时记住「直接关闭」选择）
func (a *App) ConfirmQuit(remember bool) error {
	if remember {
		if err := a.saveClosePreference(types.CloseActionQuit); err != nil {
			return err
		}
	}
	a.quitApplication()
	return nil
}

// saveClosePreference 持久化关闭按钮行为与记住选择标记（写盘失败时回滚内存标记）
func (a *App) saveClosePreference(action types.CloseAction) error {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	next := previous
	next.CloseAction = action
	next.RememberCloseAction = true
	a.settings = next
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return err
	}
	return nil
}

// #endregion
