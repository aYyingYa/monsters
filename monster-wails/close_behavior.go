package main

import (
	"context"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/tray"
	"monster-wails/internal/types"
)

// #region 关闭行为事件常量与平台窗口动作

const (
	// eventCloseRequested 请求前端弹出关闭行为确认框的事件名
	eventCloseRequested = "app:close-requested"
)

var (
	// emitCloseRequested 发送关闭确认请求事件（提取为包级变量便于单测替换）
	emitCloseRequested = func(ctx context.Context) {
		runtime.EventsEmit(ctx, eventCloseRequested)
	}
	// quitApp 结束应用（提取为包级变量便于单测替换）
	quitApp = func(ctx context.Context) {
		runtime.Quit(ctx)
	}
	// hideAppWindow 隐藏主窗口至托盘（macOS 隐藏整个应用以归还焦点，其他平台隐藏主窗口）
	hideAppWindow = func(ctx context.Context) {
		if goruntime.GOOS == "darwin" {
			runtime.Hide(ctx)
			return
		}
		runtime.WindowHide(ctx)
	}
	// showAppWindow 从托盘或单实例唤起主窗口（macOS 取消应用隐藏并置前，其他平台还原并短暂置顶置前）
	showAppWindow = func(ctx context.Context) {
		if goruntime.GOOS == "darwin" {
			runtime.Show(ctx)
			runtime.WindowUnminimise(ctx)
			runtime.WindowShow(ctx)
			return
		}
		runtime.WindowUnminimise(ctx)
		runtime.WindowShow(ctx)
		runtime.WindowSetAlwaysOnTop(ctx, true)
		runtime.WindowSetAlwaysOnTop(ctx, false)
	}
)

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
	showAppWindow(a.ctx)
}

// quitApplication 标记强制退出并结束应用（供托盘退出菜单与前端确认退出调用）
func (a *App) quitApplication() {
	a.forceQuit.Store(true)
	if a.ctx != nil {
		quitApp(a.ctx)
	}
}

// handleWindowCloseRequest 处理主窗口关闭按钮请求：按关闭行为配置直接退出、隐藏至托盘或弹窗询问
func (a *App) handleWindowCloseRequest() {
	if a.ctx == nil || a.floatingOnly {
		return
	}
	if a.forceQuit.Load() {
		a.quitApplication()
		return
	}
	settings := a.currentSettings()
	if settings.RememberCloseAction {
		if settings.CloseAction == types.CloseActionQuit {
			a.quitApplication()
			return
		}
		logStartup("handleWindowCloseRequest: hide main window to tray")
		hideAppWindow(a.ctx)
		return
	}
	emitCloseRequested(a.ctx)
}

// HideMainWindow 隐藏主窗口至托盘（remember=true 时记住「隐藏至托盘」选择）
func (a *App) HideMainWindow(remember bool) error {
	if remember {
		if err := a.saveClosePreference(types.CloseActionTray); err != nil {
			return err
		}
	}
	hideAppWindow(a.ctx)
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
