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
	// isAppWindowMinimised 查询主窗口是否最小化（提取为包级变量便于单测替换；ctx 无效时 Wails 会直接退出进程，禁止在测试环境直调）
	isAppWindowMinimised = func(ctx context.Context) bool {
		return runtime.WindowIsMinimised(ctx)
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
	a.showMainWindowFromTray()
}

// hideMainWindowToTray 隐藏主窗口至托盘并记录可见性状态（所有隐藏路径统一入口；ctx 未初始化时为空操作）
func (a *App) hideMainWindowToTray() {
	if a.ctx == nil {
		return
	}
	a.mainWindowHidden.Store(true)
	hideAppWindow(a.ctx)
}

// showMainWindowFromTray 恢复主窗口并记录可见性状态（托盘唤回、单实例唤起等所有显示路径统一入口；ctx 未初始化时为空操作）
func (a *App) showMainWindowFromTray() {
	if a.ctx == nil {
		return
	}
	a.mainWindowHidden.Store(false)
	showAppWindow(a.ctx)
}

// toggleMainWindow 切换主窗口显示/隐藏：隐藏走托盘语义（浮窗、计时与全局快捷键继续运行），显示时还原并置前
func (a *App) toggleMainWindow() {
	if a.ctx == nil || a.floatingOnly {
		return
	}
	// 已隐藏或被最小化均视为不可见，统一走恢复路径
	if a.mainWindowHidden.Load() || isAppWindowMinimised(a.ctx) {
		a.showMainWindowFromTray()
		return
	}
	a.hideMainWindowToTray()
	a.notifyIfEnabled(a.currentSettings().NotifyOnHotkey, messageHotkeyMainHidden)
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
		a.hideMainWindowToTray()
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
	a.hideMainWindowToTray()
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
