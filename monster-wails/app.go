package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	goruntime "runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/domain"
	"monster-wails/internal/floating"
	"monster-wails/internal/hotkey"
	"monster-wails/internal/notify"
	"monster-wails/internal/storage"
	"monster-wails/internal/transfer"
	"monster-wails/internal/tray"
	"monster-wails/internal/types"
	"monster-wails/internal/updater"
	"monster-wails/internal/windowutil"
)

// #region 提示文案与错误常量

const (
	// messageTimerConfirm 结束并记录成功提示
	messageTimerConfirm = "结束并记录成功"
	// messageNoTimeRecord 不计用时记录成功提示
	messageNoTimeRecord = "不计用时记录成功"
	// messageEditSuccess 修改成功提示
	messageEditSuccess = "修改成功"
	// messageTransferExportSuccess 导出成功提示
	messageTransferExportSuccess = "导出成功"
	// messageTransferImportSuccess 导入成功提示
	messageTransferImportSuccess = "导入成功"
	// messageTransferCanceled 用户取消文件选择提示
	messageTransferCanceled = "已取消"
	// messageWindowModeUnchanged 窗口模式未变化提示
	messageWindowModeUnchanged = "窗口模式未变化"
	// messageFloatingEnabled 浮窗开启提示
	messageFloatingEnabled = "浮窗已开启"
	// messageFloatingDisabled 浮窗关闭提示
	messageFloatingDisabled = "浮窗已关闭"
	// messageFormIncomplete 表单未填完整提示
	messageFormIncomplete = "请先填写怪物类型、名称与数量"
	// messageTimerAlreadyRunning 计时运行中重复开始提示
	messageTimerAlreadyRunning = "计时进行中，请勿重复开始"
	// messageTimerPausedCannotStart 计时暂停中重复开始提示
	messageTimerPausedCannotStart = "计时已暂停，请继续或取消记录"
	// messageTimerStart 开始计时通知文案
	messageTimerStart = "开始计时"
	// messageHotkeyPaused 快捷键暂停提示
	messageHotkeyPaused = "暂停计时"
	// messageHotkeyResumed 快捷键继续提示
	messageHotkeyResumed = "继续计时"
	// messageHotkeyReset 快捷键重置提示
	messageHotkeyReset = "已重置计时"
	// messageHotkeyWorldOn 切换本世界开启提示
	messageHotkeyWorldOn = "本世界：是"
	// messageHotkeyWorldOff 切换本世界关闭提示
	messageHotkeyWorldOff = "本世界：否"
	// messageHotkeyMainHidden 切换主窗口隐藏至托盘提示
	messageHotkeyMainHidden = "主窗口已隐藏至托盘"
	// eventWorldToggled 快捷键切换是否在本世界后推送给前端同步表单的事件名
	eventWorldToggled = "app:world-toggled"
	// notifyTitleTimer 计时类通知标题
	notifyTitleTimer = "Monster 怪物计数器"
	// transferFileFilterDisplay 导入导出文件对话框过滤显示名
	transferFileFilterDisplay = "JSON 文件"
	// transferFileFilterPattern 导入导出文件对话框过滤模式
	transferFileFilterPattern = "*.json"
	// exportFilePerm 导出文件权限（仅当前用户可读写）
	exportFilePerm = 0o600
	// floatingWindowWidth 浮窗模式窗口宽度
	floatingWindowWidth = 340
	// floatingWindowHeight 浮窗模式窗口高度
	floatingWindowHeight = 240
)

// ErrMonsterNotFound 待更新/删除的怪物记录不存在
var ErrMonsterNotFound = errors.New("怪物记录不存在")

// ErrAccountNotFound 待更新的账号记录不存在
var ErrAccountNotFound = errors.New("账号记录不存在")

// #endregion

// #region App 结构与构造

// App Wails 绑定层：编排存储与领域逻辑，对前端暴露全部能力
type App struct {
	// ctx Wails 运行时上下文
	ctx context.Context
	// store JSON 文件存储
	store *storage.Store
	// timer 击杀计时器（Go 侧为唯一事实源）
	timer *domain.Timer
	// persistTimerMu 计时快照落盘互斥锁（串行化读快照与写盘，避免旧快照覆盖新状态）
	persistTimerMu sync.Mutex
	// settingsMu 设置读写互斥锁
	settingsMu sync.RWMutex
	// settings 应用设置（内存缓存，随保存更新）
	settings types.Settings
	// floatingOnly 是否为浮窗子进程（不注册全局快捷键、不接管计时器写状态）
	floatingOnly bool
	// floatingMu 浮窗子进程句柄互斥锁
	floatingMu sync.Mutex
	// floatingCmd 浮窗子进程句柄（仅主进程持有）
	floatingCmd *exec.Cmd
	// captureMirror 是否为离屏采集镜像子进程
	captureMirror bool
	// mirrorGreenScreen 采集镜像绿幕底色当前生效状态（镜像子进程看门狗写、GetWindowMode 前端读）
	mirrorGreenScreen atomic.Bool
	// mirrorMu 采集镜像子进程句柄互斥锁
	mirrorMu sync.Mutex
	// mirrorCmd 采集镜像子进程句柄（仅主进程持有）
	mirrorCmd *exec.Cmd
	// stopOnce 停止信号幂等关闭
	stopOnce sync.Once
	// stopSync 心跳与看门狗停止信号
	stopSync chan struct{}
	// forceQuit 强制退出标记（托盘退出或用户确认直接关闭时置位，跳过隐藏至托盘拦截）
	forceQuit atomic.Bool
	// macWindowHooksInstalled macOS 窗口关闭原生钩子是否已接管（接管后 OnBeforeClose 仅代表退出应用）
	macWindowHooksInstalled bool
	// mainWindowHidden 主窗口是否已隐藏至托盘（所有显示/隐藏路径经收口方法统一维护）
	mainWindowHidden atomic.Bool
	// hotkeys 全局快捷键管理器
	hotkeys hotkey.Manager
	// snapshotMu 表单快照互斥锁
	snapshotMu sync.Mutex
	// formSnapshot 前端表单最新快照（快捷键/浮窗结束并记录的数据源）
	formSnapshot types.MonsterFormValues
	// hasSnapshot 表单快照是否有效
	hasSnapshot bool
	// activeDate 前端当前选中的游戏日期（快照同步，快捷键结束记录落库日期）
	activeDate string
	// updateMu 待更新版本信息互斥锁
	updateMu sync.Mutex
	// pendingUpdate 最近一次检查到的可更新版本（自动下载仅允许使用该快照，防止任意 URL 下载）
	pendingUpdate updater.UpdateInfo
}

// NewApp 创建主进程应用实例；存储目录不可用时直接 panic（桌面端无法在无持久化下工作）
func NewApp() *App {
	return newApp(false)
}

// NewFloatingApp 创建浮窗子进程应用实例（复用同一存储与绑定层）
func NewFloatingApp() *App {
	return newApp(true)
}

// NewCaptureMirrorApp 创建采集镜像子进程应用实例（复用浮窗子进程的数据只读与关闭清理语义）
func NewCaptureMirrorApp() *App {
	app := newApp(true)
	app.captureMirror = true
	return app
}

// newApp 按进程角色构造应用实例
func newApp(floatingOnly bool) *App {
	store, err := storage.NewStore("")
	if err != nil {
		panic(err)
	}
	logStartup("storage ready")
	app := &App{
		store:        store,
		timer:        domain.NewTimer(),
		floatingOnly: floatingOnly,
		stopSync:     make(chan struct{}),
	}
	app.settings = app.loadSettings()
	logStartup("settings loaded (floatingMode=%v)", app.settings.FloatingMode)
	// 启动时恢复上次持久化的表单快照与选中日期，消除前端挂载前的快捷键空窗期
	if runtimeState, err := store.LoadTimerState(); err == nil && runtimeState != nil {
		if runtimeState.FormSnapshot != nil {
			app.formSnapshot = *runtimeState.FormSnapshot
			app.hasSnapshot = true
		}
		app.activeDate = runtimeState.ActiveDate
	}
	logStartup("timer state restored (hasSnapshot=%v)", app.hasSnapshot)
	return app
}

// focusMainWindow 单实例二次启动回调：将已运行的主窗口还原并带到前台
func (a *App) focusMainWindow() {
	if a.ctx == nil || a.floatingOnly {
		return
	}
	a.showMainWindowFromTray()
}

// currentSettings 读取当前设置快照（并发安全）
func (a *App) currentSettings() types.Settings {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return a.settings
}

// loadSettings 读取并合并默认设置；存储缺失或校验失败时回退默认值
func (a *App) loadSettings() types.Settings {
	stored, err := a.store.LoadSettings()
	if err != nil || stored == nil {
		return domain.DefaultSettings()
	}
	validated, err := domain.ValidateSettings(domain.MergeSettings(*stored))
	if err != nil {
		return domain.DefaultSettings()
	}
	return validated
}

// registerHotkeys 按当前设置注册全局快捷键（先注销旧注册；浮窗进程与未初始化热键的测试实例跳过）
func (a *App) registerHotkeys() error {
	if a.floatingOnly || a.hotkeys == nil {
		return nil
	}
	bindings := map[uint32]string{}
	for action, binding := range a.currentSettings().Hotkeys {
		if binding == "" {
			continue
		}
		switch action {
		case types.HotkeyActionTimerStart:
			bindings[hotkey.ActionTimerStart] = string(binding)
		case types.HotkeyActionTimerPauseResume:
			bindings[hotkey.ActionTimerPauseResume] = string(binding)
		case types.HotkeyActionTimerStop:
			bindings[hotkey.ActionTimerStop] = string(binding)
		case types.HotkeyActionTimerReset:
			bindings[hotkey.ActionTimerReset] = string(binding)
		case types.HotkeyActionToggleWorld:
			bindings[hotkey.ActionToggleWorld] = string(binding)
		case types.HotkeyActionToggleMainWindow:
			bindings[hotkey.ActionToggleMainWindow] = string(binding)
		}
	}
	return a.hotkeys.Register(bindings)
}

// notifyIfEnabled 开关开启时发送系统通知
func (a *App) notifyIfEnabled(enabled bool, message string) {
	if !enabled {
		return
	}
	notify.Notify(notifyTitleTimer, message, a.currentSettings().NotifyDurationMs)
}

// notifyLimitIfReached 记录落库后判定该类型是否达到上限并通知
func (a *App) notifyLimitIfReached(date string, monsterType types.MonsterType) {
	settings := a.currentSettings()
	if !settings.NotifyOnLimitReached {
		return
	}
	monsters, err := a.store.LoadMonsters(date)
	if err != nil || !domain.IsLimitReached(monsters, monsterType) {
		return
	}
	limit := types.DefaultMonsterCountLimit
	if monsterType == types.MonsterTypeElite {
		limit = types.EliteMonsterCountLimit
	}
	notify.Notify(notifyTitleTimer, fmt.Sprintf("%s 已达上限 %d/%d", monsterType, limit, limit), settings.NotifyDurationMs)
}

// startup Wails 启动回调，保存运行时上下文并按进程角色启动服务
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	logStartup("OnStartup enter (floating=%v, captureMirror=%v)", a.floatingOnly, a.captureMirror)
	if a.captureMirror {
		a.startCaptureMirrorServices(ctx)
		return
	}
	if a.floatingOnly {
		a.startFloatingServices(ctx)
		logStartup("startFloatingServices done")
		return
	}
	a.startMainServices()
	a.startAutoUpdateCheck()
	logStartup("startMainServices done")
	if goruntime.GOOS == "darwin" {
		a.macWindowHooksInstalled = windowutil.InstallMainWindowHooks(a.handleWindowCloseRequest, a.showMainWindow)
		logStartup("installMainWindowHooks installed=%v", a.macWindowHooksInstalled)
	}
	// 延迟诊断：若前端因代理/网络拦截未触发 OnDomReady，也能记录主窗口真实状态
	time.AfterFunc(2*time.Second, func() {
		logStartup("delayed check (2s): main window state=%s", windowutil.DescribeMainWindow())
	})
	// 热键注册移至窗口创建后异步执行并带超时保护，避免阻塞主窗口启动
	a.hotkeys = hotkey.New(a.handleHotkeyAction)
	go func() {
		if err := a.registerHotkeys(); err != nil {
			logStartup("registerHotkeys err: %v", err)
			println("启动注册全局快捷键失败:", err.Error())
			return
		}
		logStartup("registerHotkeys ok")
	}()
}

// shutdown Wails 关闭回调（兜底停止心跳、浮窗子进程并移除托盘图标）
func (a *App) shutdown(ctx context.Context) {
	logStartup("OnShutdown called")
	tray.Stop()
	a.stopServices()
}

// cleanupBeforeQuit 退出应用前停止心跳、浮窗子进程、全局快捷键并移除托盘图标
func (a *App) cleanupBeforeQuit() {
	a.forceQuit.Store(true)
	a.stopServices()
	if a.hotkeys != nil {
		_ = a.hotkeys.Close()
	}
	tray.Stop()
}

// onBeforeClose Wails 关闭前回调：浮窗进程或已确认退出时清理并放行；macOS 接管窗口关闭后此处仅响应 Cmd+Q / Dock 退出；其他平台按关闭行为配置处理
func (a *App) onBeforeClose(ctx context.Context) bool {
	logStartup("OnBeforeClose called (floating=%v, forceQuit=%v)", a.floatingOnly, a.forceQuit.Load())
	if a.floatingOnly || a.forceQuit.Load() {
		a.cleanupBeforeQuit()
		return false
	}
	// macOS 窗口关闭按钮已由原生钩子接管，走到这里说明是 Cmd+Q / Dock 退出，直接退出应用
	if a.macWindowHooksInstalled {
		logStartup("OnBeforeClose: macOS explicit app quit")
		a.cleanupBeforeQuit()
		return false
	}
	settings := a.currentSettings()
	if settings.RememberCloseAction {
		if settings.CloseAction == types.CloseActionQuit {
			a.cleanupBeforeQuit()
			return false
		}
		logStartup("OnBeforeClose: hide main window to tray")
		a.hideMainWindowToTray()
		return true
	}
	// 未记住选择：拦截关闭，通知前端弹出行为确认框
	emitCloseRequested(ctx)
	return true
}

// #endregion

// #region 日期与怪物记录

// GetGameDate 获取当前游戏日期（凌晨 4 点换日，YYYY-MM-DD）
func (a *App) GetGameDate() string {
	return domain.GameDateString(time.Now())
}

// ListDates 列出全部日期文件（升序）
func (a *App) ListDates() ([]string, error) {
	return a.store.ListDates()
}

// EnsureDate 确保日期在索引中存在（不存在时创建空记录）
func (a *App) EnsureDate(date string) error {
	return a.store.EnsureDate(date)
}

// LoadMonsters 读取指定日期的怪物记录
func (a *App) LoadMonsters(date string) ([]types.Monster, error) {
	return a.store.LoadMonsters(date)
}

// appendMonster 追加记录并落库，返回最新历史状态
func (a *App) appendMonster(date string, values types.MonsterFormValues, usedTime int64) (types.RecordResult, error) {
	count, err := domain.ValidateMonsterForm(values)
	if err != nil {
		return types.RecordResult{}, err
	}
	monster := types.Monster{
		ID:               domain.MustUUID(),
		Name:             values.Name,
		Count:            count,
		Type:             values.Type,
		IsInCurrentWorld: values.IsInCurrentWorld,
		Time:             time.Now().UnixMilli(),
		UsedTime:         usedTime,
	}
	monsters, err := a.store.LoadMonsters(date)
	if err != nil {
		return types.RecordResult{}, err
	}
	if err := a.store.SaveMonsters(date, append(monsters, monster)); err != nil {
		return types.RecordResult{}, err
	}
	// 记录落库后判定该类型是否达到上限并通知（桌面端）
	a.notifyLimitIfReached(date, monster.Type)
	history, err := a.saveHistoryEntry(values, count)
	if err != nil {
		return types.RecordResult{}, err
	}
	return types.RecordResult{Monster: monster, History: history}, nil
}

// saveHistoryEntry 保存名称/类型/数量历史并落库
func (a *App) saveHistoryEntry(values types.MonsterFormValues, count int) (types.HistoryState, error) {
	state, err := a.store.LoadHistory()
	if err != nil {
		return types.HistoryState{}, err
	}
	next := domain.SaveMonsterHistory(state, values.Name, values.Type, fmt.Sprintf("%d", count))
	if err := a.store.SaveHistory(next); err != nil {
		return types.HistoryState{}, err
	}
	return next, nil
}

// ConfirmTimedRecord 结束计时并记录：校验表单 → 停止计时 → 落库
func (a *App) ConfirmTimedRecord(date string, values types.MonsterFormValues) (types.RecordResult, error) {
	// 先校验再停计时，避免校验失败丢失计时（与 React 版 stopTimer 时机一致）
	if _, err := domain.ValidateMonsterForm(values); err != nil {
		return types.RecordResult{}, err
	}
	elapsed := a.stopTimer().ElapsedMs
	result, err := a.appendMonster(date, values, elapsed)
	if err != nil {
		return types.RecordResult{}, err
	}
	result.Message = messageTimerConfirm
	// 计时结束通知（结束并记录成功即计时闭环）
	a.notifyIfEnabled(a.currentSettings().NotifyOnTimerEnd, messageTimerConfirm)
	return result, nil
}

// InsertNoTimeRecord 不计用时直接插入记录
func (a *App) InsertNoTimeRecord(date string, values types.MonsterFormValues) (types.RecordResult, error) {
	result, err := a.appendMonster(date, values, 0)
	if err != nil {
		return types.RecordResult{}, err
	}
	result.Message = messageNoTimeRecord
	return result, nil
}

// UpdateMonster 更新既有怪物记录（保留原时间与用时）
func (a *App) UpdateMonster(date string, id string, values types.MonsterFormValues) (types.RecordResult, error) {
	count, err := domain.ValidateMonsterForm(values)
	if err != nil {
		return types.RecordResult{}, err
	}
	monsters, err := a.store.LoadMonsters(date)
	if err != nil {
		return types.RecordResult{}, err
	}
	var updated *types.Monster
	for index, monster := range monsters {
		if monster.ID != id {
			continue
		}
		monsters[index].Name = values.Name
		monsters[index].Count = count
		monsters[index].Type = values.Type
		monsters[index].IsInCurrentWorld = values.IsInCurrentWorld
		updated = &monsters[index]
	}
	if updated == nil {
		return types.RecordResult{}, ErrMonsterNotFound
	}
	if err := a.store.SaveMonsters(date, monsters); err != nil {
		return types.RecordResult{}, err
	}
	history, err := a.saveHistoryEntry(values, count)
	if err != nil {
		return types.RecordResult{}, err
	}
	return types.RecordResult{Monster: *updated, History: history, Message: messageEditSuccess}, nil
}

// DeleteMonster 删除指定怪物记录
func (a *App) DeleteMonster(date string, id string) error {
	monsters, err := a.store.LoadMonsters(date)
	if err != nil {
		return err
	}
	next := make([]types.Monster, 0, len(monsters))
	for _, monster := range monsters {
		if monster.ID != id {
			next = append(next, monster)
		}
	}
	return a.store.SaveMonsters(date, next)
}

// #endregion

// #region 历史与级联

// LoadHistory 读取历史状态（名称映射 + 键序 + 级联默认值）
func (a *App) LoadHistory() (types.HistoryState, error) {
	return a.store.LoadHistory()
}

// mutateHistory 历史变更通用流程：读取 → 领域变换 → 落库 → 返回新状态
func (a *App) mutateHistory(mutate func(types.HistoryState) types.HistoryState) (types.HistoryState, error) {
	state, err := a.store.LoadHistory()
	if err != nil {
		return types.HistoryState{}, err
	}
	next := mutate(state)
	if err := a.store.SaveHistory(next); err != nil {
		return types.HistoryState{}, err
	}
	return next, nil
}

// SetDefaultName 设置指定类型的默认怪物名称
func (a *App) SetDefaultName(monsterType types.MonsterType, name string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.SetDefaultName(state, monsterType, name)
	})
}

// SetDefaultCount 设置指定名称的默认怪物数量
func (a *App) SetDefaultCount(name string, count string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.SetDefaultCount(state, name, count)
	})
}

// UpdateMonsterRecord 更新名称记录（改名与数量列表整体替换）
func (a *App) UpdateMonsterRecord(oldName string, name string, counts []string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.UpdateMonsterRecord(state, oldName, name, counts)
	})
}

// RemoveMonsterRecord 删除名称记录
func (a *App) RemoveMonsterRecord(name string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.RemoveMonsterRecord(state, name)
	})
}

// UpdateCount 更新指定名称的某个数量项
func (a *App) UpdateCount(name string, oldCount string, newCount string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.UpdateCount(state, name, oldCount, newCount)
	})
}

// RemoveCount 删除指定名称的某个数量项
func (a *App) RemoveCount(name string, count string) (types.HistoryState, error) {
	return a.mutateHistory(func(state types.HistoryState) types.HistoryState {
		return domain.RemoveCount(state, name, count)
	})
}

// CascadeOnTypeChange 切换类型后的级联取值（含 toast 文案）
func (a *App) CascadeOnTypeChange(monsterType types.MonsterType) (types.CascadeResult, error) {
	state, err := a.store.LoadHistory()
	if err != nil {
		return types.CascadeResult{}, err
	}
	return domain.CascadeOnTypeChange(state, monsterType), nil
}

// CascadeOnNameSelect 选中名称后的级联取值（含 toast 文案）
func (a *App) CascadeOnNameSelect(name string) (types.CascadeResult, error) {
	state, err := a.store.LoadHistory()
	if err != nil {
		return types.CascadeResult{}, err
	}
	return domain.CascadeOnNameSelect(state, name), nil
}

// SaveDishConfig 校验并保存可点菜行字样与配置列表，返回最新历史状态
func (a *App) SaveDishConfig(rowTitle string, items []types.DishItem) (types.HistoryState, error) {
	state, err := a.store.LoadHistory()
	if err != nil {
		return types.HistoryState{}, err
	}
	next, err := domain.SetDishConfig(state, rowTitle, items)
	if err != nil {
		return types.HistoryState{}, err
	}
	if err := a.store.SaveHistory(next); err != nil {
		return types.HistoryState{}, err
	}
	return next, nil
}

// #endregion

// #region 统计摘要

// GetSummary 构建两张统计卡片的全部展示数据
func (a *App) GetSummary(date string, query types.SummaryFormQuery) (types.SummaryResult, error) {
	monsters, err := a.store.LoadMonsters(date)
	if err != nil {
		return types.SummaryResult{}, err
	}
	return domain.BuildSummary(monsters, query.FormType, query.FormName, query.FormCount), nil
}

// #endregion

// #region 计时器

// startTimer 开始计时并同步快照到浮窗
func (a *App) startTimer() types.TimerState {
	state := a.timer.Start()
	a.persistTimerState()
	return state
}

// pauseTimer 暂停计时并同步快照到浮窗
func (a *App) pauseTimer() types.TimerState {
	state := a.timer.Pause()
	a.persistTimerState()
	return state
}

// resumeTimer 继续计时并同步快照到浮窗
func (a *App) resumeTimer() types.TimerState {
	state := a.timer.Resume()
	a.persistTimerState()
	return state
}

// stopTimer 停止计时并同步快照到浮窗
func (a *App) stopTimer() types.TimerState {
	state := a.timer.Stop()
	a.persistTimerState()
	return state
}

// resetTimer 重置计时器并同步快照到浮窗
func (a *App) resetTimer() types.TimerState {
	state := a.timer.Reset()
	a.persistTimerState()
	return state
}

// TimerStart 开始计时
func (a *App) TimerStart() types.TimerState { return a.startTimer() }

// TimerPause 暂停计时
func (a *App) TimerPause() types.TimerState { return a.pauseTimer() }

// TimerResume 继续计时
func (a *App) TimerResume() types.TimerState { return a.resumeTimer() }

// TimerStop 停止计时并返回最终用时
func (a *App) TimerStop() types.TimerState { return a.stopTimer() }

// TimerReset 重置计时器（取消记录）
func (a *App) TimerReset() types.TimerState { return a.resetTimer() }

// TimerGetState 获取计时器当前状态快照（浮窗进程读取主进程落盘的快照）
func (a *App) TimerGetState() types.TimerState {
	if a.floatingOnly {
		if runtimeState, err := a.store.LoadTimerState(); err == nil && runtimeState != nil {
			return runtimeState.TimerState
		}
	}
	return a.timer.State()
}

// #endregion

// #region 账号管理

// ListAccounts 读取全部账号并构建卡片视图（脱敏 + 高亮判定）
func (a *App) ListAccounts() ([]types.AccountView, error) {
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	views := make([]types.AccountView, 0, len(accounts))
	for _, record := range accounts {
		views = append(views, types.AccountView{
			Record:           record,
			MaskedAccount:    domain.MaskAccount(record.Account),
			ExtraHighlighted: domain.IsExtraInfoHighlighted(record.HighlightRule, record.HighlightWeekdays, record.UpdatedAt, now),
		})
	}
	return views, nil
}

// validateAccountWithDuplicate 校验账号表单并拦截重复 uid（excludeID 用于编辑时排除自身）
func (a *App) validateAccountWithDuplicate(values types.AccountFormValues, excludeID string) error {
	if err := domain.ValidateAccountForm(values); err != nil {
		return err
	}
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return err
	}
	for _, account := range accounts {
		if account.UID == values.UID && account.ID != excludeID {
			return domain.ErrDuplicateUID
		}
	}
	return nil
}

// AddAccount 新增账号（保存即刷新高亮锚点）
func (a *App) AddAccount(values types.AccountFormValues) error {
	if err := a.validateAccountWithDuplicate(values, ""); err != nil {
		return err
	}
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return err
	}
	record := types.AccountRecord{
		ID:                domain.MustUUID(),
		UID:               values.UID,
		AccountName:       values.AccountName,
		Account:           values.Account,
		Password:          values.Password,
		ExtraInfo:         values.ExtraInfo,
		HighlightRule:     values.HighlightRule,
		HighlightWeekdays: values.HighlightWeekdays,
		UpdatedAt:         time.Now().UnixMilli(),
	}
	return a.store.SaveAccounts(append(accounts, record))
}

// UpdateAccount 更新账号（按 id 覆盖，保存即刷新高亮锚点）
func (a *App) UpdateAccount(id string, values types.AccountFormValues) error {
	if err := a.validateAccountWithDuplicate(values, id); err != nil {
		return err
	}
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return err
	}
	found := false
	for index, account := range accounts {
		if account.ID != id {
			continue
		}
		found = true
		accounts[index] = types.AccountRecord{
			ID:                id,
			UID:               values.UID,
			AccountName:       values.AccountName,
			Account:           values.Account,
			Password:          values.Password,
			ExtraInfo:         values.ExtraInfo,
			HighlightRule:     values.HighlightRule,
			HighlightWeekdays: values.HighlightWeekdays,
			UpdatedAt:         time.Now().UnixMilli(),
		}
	}
	if !found {
		return ErrAccountNotFound
	}
	return a.store.SaveAccounts(accounts)
}

// DeleteAccount 删除账号
func (a *App) DeleteAccount(id string) error {
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return err
	}
	next := make([]types.AccountRecord, 0, len(accounts))
	for _, account := range accounts {
		if account.ID != id {
			next = append(next, account)
		}
	}
	return a.store.SaveAccounts(next)
}

// #endregion

// #region 剪贴板

// CopyText 复制文本到系统剪贴板
func (a *App) CopyText(text string) (bool, error) {
	if err := runtime.ClipboardSetText(a.ctx, text); err != nil {
		return false, err
	}
	return true, nil
}

// CopyImage 复制 PNG 图片（Base64）到系统剪贴板（统计卡片截图用）
func (a *App) CopyImage(pngBase64 string) (bool, error) {
	pngBytes, err := base64.StdEncoding.DecodeString(pngBase64)
	if err != nil {
		return false, fmt.Errorf("图片数据解码失败: %w", err)
	}
	if err := writeImageToClipboard(a.ctx, pngBytes); err != nil {
		return false, err
	}
	return true, nil
}

// #endregion

// #region 数据导入导出

// askSavePath 弹出保存文件对话框，返回选择路径（取消时返回空串）
func (a *App) askSavePath(defaultName string) (string, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: transferFileFilterDisplay, Pattern: transferFileFilterPattern},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	return path, nil
}

// askOpenPath 弹出打开文件对话框，返回选择路径（取消时返回空串）
func (a *App) askOpenPath() (string, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Filters: []runtime.FileFilter{
			{DisplayName: transferFileFilterDisplay, Pattern: transferFileFilterPattern},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开文件对话框失败: %w", err)
	}
	return path, nil
}

// readTransferFile 读取导入文件内容
func readTransferFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取导入文件失败: %w", err)
	}
	return raw, nil
}

// ExportChudiData 导出锄地数据：构建信封 → 保存文件对话框 → 写盘
func (a *App) ExportChudiData() (string, error) {
	dates, files, err := a.store.ExportMonsters()
	if err != nil {
		return "", err
	}
	history, err := a.store.LoadHistory()
	if err != nil {
		return "", err
	}
	data := types.ChudiTransferData{Dates: dates, Files: files, History: history}
	payload, err := transfer.MarshalChudi(data, time.Now())
	if err != nil {
		return "", err
	}
	savePath, err := a.askSavePath(transfer.SuggestFileName(types.TransferKindChudi, time.Now()))
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return messageTransferCanceled, nil
	}
	if err := os.WriteFile(savePath, payload, exportFilePerm); err != nil {
		return "", fmt.Errorf("写入导出文件失败: %w", err)
	}
	return messageTransferExportSuccess, nil
}

// PreviewChudiImport 打开文件对话框并解析校验锄地导入文件，返回预览（含数据与概况）
func (a *App) PreviewChudiImport() (types.ChudiImportPreview, error) {
	openPath, err := a.askOpenPath()
	if err != nil {
		return types.ChudiImportPreview{}, err
	}
	if openPath == "" {
		return types.ChudiImportPreview{Canceled: true}, nil
	}
	raw, err := readTransferFile(openPath)
	if err != nil {
		return types.ChudiImportPreview{}, err
	}
	data, err := transfer.ParseChudi(raw)
	if err != nil {
		return types.ChudiImportPreview{}, err
	}
	return types.ChudiImportPreview{
		Data:    data,
		Summary: transfer.SummarizeChudi(data),
	}, nil
}

// ApplyChudiImport 应用锄地导入数据（与本地合并，本地已存在的日期与名称配置为主；数据已经预览接口校验，此处再防御性校验一次）
func (a *App) ApplyChudiImport(data types.ChudiTransferData) (string, error) {
	if err := transfer.NormalizeChudi(&data); err != nil {
		return "", err
	}
	localDates, localFiles, err := a.store.ExportMonsters()
	if err != nil {
		return "", err
	}
	localHistory, err := a.store.LoadHistory()
	if err != nil {
		return "", err
	}
	merged := transfer.MergeChudi(localDates, localFiles, localHistory, data)
	if err := a.store.ReplaceMonsters(merged.Dates, merged.Files); err != nil {
		return "", err
	}
	if err := a.store.SaveHistory(merged.History); err != nil {
		return "", err
	}
	return messageTransferImportSuccess, nil
}

// ExportGuajidiData 导出呱唧地数据：构建信封 → 保存文件对话框 → 写盘
func (a *App) ExportGuajidiData() (string, error) {
	accounts, err := a.store.ListAccounts()
	if err != nil {
		return "", err
	}
	data := types.GuajidiTransferData{Accounts: accounts}
	payload, err := transfer.MarshalGuajidi(data, time.Now())
	if err != nil {
		return "", err
	}
	savePath, err := a.askSavePath(transfer.SuggestFileName(types.TransferKindGuajidi, time.Now()))
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return messageTransferCanceled, nil
	}
	if err := os.WriteFile(savePath, payload, exportFilePerm); err != nil {
		return "", fmt.Errorf("写入导出文件失败: %w", err)
	}
	return messageTransferExportSuccess, nil
}

// PreviewGuajidiImport 打开文件对话框并解析校验呱唧地导入文件，返回预览（含数据与概况）
func (a *App) PreviewGuajidiImport() (types.GuajidiImportPreview, error) {
	openPath, err := a.askOpenPath()
	if err != nil {
		return types.GuajidiImportPreview{}, err
	}
	if openPath == "" {
		return types.GuajidiImportPreview{Canceled: true}, nil
	}
	raw, err := readTransferFile(openPath)
	if err != nil {
		return types.GuajidiImportPreview{}, err
	}
	data, err := transfer.ParseGuajidi(raw)
	if err != nil {
		return types.GuajidiImportPreview{}, err
	}
	return types.GuajidiImportPreview{
		Data:    data,
		Summary: transfer.SummarizeGuajidi(data),
	}, nil
}

// ApplyGuajidiImport 应用呱唧地导入数据（按 uid 与本地合并，本地已存在账号为主；数据已经预览接口校验，此处再防御性校验一次）
func (a *App) ApplyGuajidiImport(data types.GuajidiTransferData) (string, error) {
	if err := transfer.NormalizeGuajidi(&data); err != nil {
		return "", err
	}
	localAccounts, err := a.store.ListAccounts()
	if err != nil {
		return "", err
	}
	merged := transfer.MergeGuajidi(localAccounts, data)
	if err := a.store.SaveAccounts(merged.Accounts); err != nil {
		return "", err
	}
	return messageTransferImportSuccess, nil
}

// #endregion

// #region 设置与全局快捷键

// GetSettings 读取当前设置（含默认合并结果）
func (a *App) GetSettings() (types.Settings, error) {
	return a.currentSettings(), nil
}

// syncFloatingPositionFromDisk 从磁盘同步最新浮窗位置与重置标记，防止主进程用内存旧值覆盖浮窗进程拖动的结果
func (a *App) syncFloatingPositionFromDisk() {
	stored, err := a.store.LoadSettings()
	if err != nil || stored == nil {
		return
	}
	merged := domain.MergeSettings(*stored)
	a.settingsMu.Lock()
	a.settings.FloatingX = merged.FloatingX
	a.settings.FloatingY = merged.FloatingY
	a.settings.HasFloatingPosition = merged.HasFloatingPosition
	a.settings.FloatingResetAt = merged.FloatingResetAt
	a.settingsMu.Unlock()
}

// SaveSettings 校验并保存设置，随后重注册全局快捷键（注册失败回滚旧配置，避免改键失败导致快捷键全失效）
func (a *App) SaveSettings(next types.Settings) (types.Settings, error) {
	validated, err := domain.ValidateSettings(next)
	if err != nil {
		return types.Settings{}, err
	}
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	validated.FloatingX = previous.FloatingX
	validated.FloatingY = previous.FloatingY
	validated.HasFloatingPosition = previous.HasFloatingPosition
	validated.FloatingResetAt = previous.FloatingResetAt
	a.settings = validated
	a.settingsMu.Unlock()
	if err := a.registerHotkeys(); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		_ = a.registerHotkeys()
		return types.Settings{}, err
	}
	if err := a.store.SaveSettings(validated); err != nil {
		return types.Settings{}, err
	}
	return validated, nil
}

// SetTimerFormSnapshot 同步前端表单快照（快捷键与浮窗的结束并记录数据源；nil 视为无效）
func (a *App) SetTimerFormSnapshot(values *types.MonsterFormValues) {
	a.snapshotMu.Lock()
	if values == nil {
		a.hasSnapshot = false
	} else {
		a.formSnapshot = *values
		a.hasSnapshot = true
	}
	a.snapshotMu.Unlock()
	// 锁外落盘，供浮窗进程实时展示当前名称与数量（persistTimerState 内部会再次读取快照锁）
	a.persistTimerState()
}

// GetFormSnapshot 获取当前表单快照（浮窗进程读取主进程落盘的快照）
func (a *App) GetFormSnapshot() *types.MonsterFormValues {
	if a.floatingOnly {
		if runtimeState, err := a.store.LoadTimerState(); err == nil && runtimeState != nil {
			return runtimeState.FormSnapshot
		}
		return nil
	}
	values, ok := a.readSnapshot()
	if !ok {
		return nil
	}
	return &values
}

// SetActiveDate 同步前端当前选中的游戏日期并落盘（快捷键结束记录落库到该日期，重启可恢复）
func (a *App) SetActiveDate(date string) {
	a.snapshotMu.Lock()
	a.activeDate = date
	a.snapshotMu.Unlock()
	a.persistTimerState()
}

// readSnapshot 读取表单快照（未同步时返回失败）
func (a *App) readSnapshot() (types.MonsterFormValues, bool) {
	a.snapshotMu.Lock()
	defer a.snapshotMu.Unlock()
	return a.formSnapshot, a.hasSnapshot
}

// startTimerBySnapshot 校验表单快照后开始计时（全局快捷键与浮窗共用；非空闲状态拒绝重复开始，避免清零已计时长）
func (a *App) startTimerBySnapshot() (types.TimerState, error) {
	switch a.timer.State().Mode {
	case types.TimerModeRunning:
		return types.TimerState{}, errors.New(messageTimerAlreadyRunning)
	case types.TimerModePaused:
		return types.TimerState{}, errors.New(messageTimerPausedCannotStart)
	}
	values, ok := a.readSnapshot()
	if !ok {
		return types.TimerState{}, errors.New(messageFormIncomplete)
	}
	if _, err := domain.ValidateMonsterForm(values); err != nil {
		return types.TimerState{}, err
	}
	return a.startTimer(), nil
}

// TimerStartBySnapshot 快照驱动开始计时（浮窗面板调用）
func (a *App) TimerStartBySnapshot() (types.TimerState, error) {
	return a.startTimerBySnapshot()
}

// TimerStopBySnapshot 快照驱动结束并记录（浮窗面板与快捷键共用，落库到前端选中的日期）
func (a *App) TimerStopBySnapshot() (types.RecordResult, error) {
	values, ok := a.readSnapshot()
	if !ok {
		return types.RecordResult{}, errors.New(messageFormIncomplete)
	}
	a.snapshotMu.Lock()
	date := a.activeDate
	a.snapshotMu.Unlock()
	if date == "" {
		date = domain.GameDateString(time.Now())
	}
	return a.ConfirmTimedRecord(date, values)
}

// handleHotkeyAction 全局快捷键分发（运行于热键管理 goroutine；Go 直接执行，主界面经轮询自动联动）
func (a *App) handleHotkeyAction(actionID uint32) {
	notifyHotkey := a.currentSettings().NotifyOnHotkey
	switch actionID {
	case hotkey.ActionTimerStart:
		if _, err := a.startTimerBySnapshot(); err != nil {
			a.notifyIfEnabled(notifyHotkey, err.Error())
			return
		}
		a.notifyIfEnabled(notifyHotkey, messageTimerStart)
	case hotkey.ActionTimerPauseResume:
		mode := a.timer.State().Mode
		if mode == types.TimerModeRunning {
			a.pauseTimer()
			a.notifyIfEnabled(notifyHotkey, messageHotkeyPaused)
			return
		}
		if mode == types.TimerModePaused {
			a.resumeTimer()
			a.notifyIfEnabled(notifyHotkey, messageHotkeyResumed)
		}
	case hotkey.ActionTimerStop:
		// 结束并记录：计时结束与上限通知在记录链路内统一触发
		if _, err := a.TimerStopBySnapshot(); err != nil {
			a.notifyIfEnabled(notifyHotkey, err.Error())
		}
	case hotkey.ActionTimerReset:
		// 重置计时：归零并取消记录（空闲时为空操作，与界面重置按钮语义一致）
		a.resetTimer()
		a.notifyIfEnabled(notifyHotkey, messageHotkeyReset)
	case hotkey.ActionToggleWorld:
		// 切换是否在本世界：翻转表单快照并推送事件让前端同步开关
		a.toggleWorldBySnapshot()
	case hotkey.ActionToggleMainWindow:
		// 切换主窗口显示/隐藏：隐藏至托盘（浮窗、计时与快捷键继续运行），显示时还原置前
		a.toggleMainWindow()
	}
}

// toggleWorldBySnapshot 翻转表单快照的「是否在本世界」（无快照时按精英怪默认值初始化），推送事件给前端并通知
func (a *App) toggleWorldBySnapshot() {
	notifyHotkey := a.currentSettings().NotifyOnHotkey
	a.snapshotMu.Lock()
	snapshot := a.formSnapshot
	if !a.hasSnapshot {
		snapshot = types.MonsterFormValues{Type: types.MonsterTypeElite, IsInCurrentWorld: true}
	}
	snapshot.IsInCurrentWorld = !snapshot.IsInCurrentWorld
	a.formSnapshot = snapshot
	a.hasSnapshot = true
	a.snapshotMu.Unlock()
	a.persistTimerState()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, eventWorldToggled, snapshot.IsInCurrentWorld)
	}
	message := messageHotkeyWorldOff
	if snapshot.IsInCurrentWorld {
		message = messageHotkeyWorldOn
	}
	a.notifyIfEnabled(notifyHotkey, message)
}

// GetWindowMode 窗口模式信息（前端启动时确定渲染形态：浮窗子进程渲染浮窗，主进程渲染主界面）
func (a *App) GetWindowMode() types.WindowModeInfo {
	return types.WindowModeInfo{
		Floating:                 a.floatingOnly,
		CaptureMirror:            a.captureMirror,
		CaptureMirrorGreenScreen: a.mirrorGreenScreen.Load(),
		Version:                  appVersion,
	}
}

// SetFloatingMode 开启或关闭独立浮窗子进程（无需重启主程序）
func (a *App) SetFloatingMode(enabled bool) (string, error) {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	if a.settings.FloatingMode == enabled {
		a.settingsMu.Unlock()
		return messageWindowModeUnchanged, nil
	}
	previous := a.settings
	a.settings.FloatingMode = enabled
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		return "", err
	}
	if !enabled {
		a.stopFloatingWindow()
		return messageFloatingDisabled, nil
	}
	if err := a.startFloatingWindow(); err != nil {
		// 拉起失败回滚设置，避免设置页显示已开启但实际无浮窗
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		_ = a.store.SaveSettings(previous)
		return "", err
	}
	return messageFloatingEnabled, nil
}

// SetFloatingClickThrough 设置桌面原浮窗鼠标穿透（浮窗进程看门狗检测设置变更后原生生效；镜像进程跳过穿透避免分层样式污染 WGC 采集）
func (a *App) SetFloatingClickThrough(enabled bool) (types.Settings, error) {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	a.settings.FloatingClickThrough = enabled
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		return types.Settings{}, err
	}
	if a.floatingOnly && !a.captureMirror {
		if err := floating.SetClickThrough(enabled); err != nil {
			return types.Settings{}, err
		}
	}
	return next, nil
}

// ResetFloatingPosition 重置浮窗位置为居中（浮窗进程检测 FloatingResetAt 变更后执行居中）
func (a *App) ResetFloatingPosition() error {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	a.settings.FloatingX = -1
	a.settings.FloatingY = -1
	a.settings.HasFloatingPosition = false
	a.settings.FloatingResetAt = time.Now().UnixMilli()
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		return err
	}
	if a.floatingOnly {
		if err := floating.CenterWindow(); err != nil {
			return err
		}
	}
	return nil
}

// GetWindowPosition 获取当前浮窗左上角相对主屏左上角的逻辑坐标（DIP，支持多显示器负坐标）
func (a *App) GetWindowPosition() domain.WindowPosition {
	x, y, err := floating.GetWindowPosition()
	if err != nil {
		logStartup("GetWindowPosition err: %v", err)
		return domain.WindowPosition{}
	}
	return domain.WindowPosition{X: x, Y: y}
}

// SetWindowPosition 实时移动当前浮窗（拖动过程中高频调用，不写磁盘；原生 SetWindowPos 保持置顶）
func (a *App) SetWindowPosition(x int, y int) {
	if err := floating.SetWindowPosition(x, y); err != nil {
		logStartup("SetWindowPosition err: %v", err)
	}
}

// UpdateFloatingPosition 拖动结束时持久化浮窗位置（先读磁盘最新设置合并，避免覆盖主进程刚保存的配置）
func (a *App) UpdateFloatingPosition(x int, y int) error {
	next := a.currentSettings()
	if stored, err := a.store.LoadSettings(); err == nil && stored != nil {
		next = domain.MergeSettings(*stored)
	}
	next.FloatingX = x
	next.FloatingY = y
	next.HasFloatingPosition = true
	if err := a.store.SaveSettings(next); err != nil {
		return err
	}
	a.settingsMu.Lock()
	a.settings.FloatingX = x
	a.settings.FloatingY = y
	a.settings.HasFloatingPosition = true
	a.settingsMu.Unlock()
	logStartup("UpdateFloatingPosition saved (x=%d, y=%d)", x, y)
	return nil
}

// #endregion
