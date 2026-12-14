package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"monster-wails/internal/domain"
	"monster-wails/internal/hotkey"
	"monster-wails/internal/storage"
	"monster-wails/internal/types"
)

// #region 测试构造

// newTestApp 创建使用临时目录存储的应用实例
func newTestApp(t *testing.T) *App {
	t.Helper()
	store, err := storage.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建测试存储失败: %v", err)
	}
	return &App{store: store, timer: domain.NewTimer()}
}

// eliteForm 合法精英怪表单
func eliteForm(name, count string) types.MonsterFormValues {
	return types.MonsterFormValues{
		Name:             name,
		Count:            count,
		Type:             types.MonsterTypeElite,
		IsInCurrentWorld: true,
	}
}

// validAccountForm 合法账号表单
func validAccountForm() types.AccountFormValues {
	return types.AccountFormValues{
		UID:         "123456789",
		AccountName: "测试账号",
		Account:     "13812345678",
		Password:    "secret",
	}
}

// #endregion

// #region 怪物记录编排测试

func TestApp_MonsterRecordFlow(t *testing.T) {
	app := newTestApp(t)
	const date = "2026-12-09"

	// 不计用时插入：落库 + 历史写入
	noTimeResult, err := app.InsertNoTimeRecord(date, eliteForm("月铁", "30"))
	if err != nil {
		t.Fatalf("InsertNoTimeRecord 失败: %v", err)
	}
	if noTimeResult.Monster.Count != 30 || noTimeResult.Monster.UsedTime != 0 {
		t.Errorf("不计用时记录 = %+v，期望 count=30 usedTime=0", noTimeResult.Monster)
	}
	if noTimeResult.Message != messageNoTimeRecord {
		t.Errorf("提示 = %q，期望 %q", noTimeResult.Message, messageNoTimeRecord)
	}

	// 计时记录：先开始计时，确认后用时应大于等待时长
	app.timer.Start()
	time.Sleep(20 * time.Millisecond)
	timedResult, err := app.ConfirmTimedRecord(date, eliteForm("月铁", "26"))
	if err != nil {
		t.Fatalf("ConfirmTimedRecord 失败: %v", err)
	}
	if timedResult.Monster.UsedTime < 20 {
		t.Errorf("计时记录用时 = %dms，期望 >= 20ms", timedResult.Monster.UsedTime)
	}
	if timedResult.Message != messageTimerConfirm {
		t.Errorf("提示 = %q，期望 %q", timedResult.Message, messageTimerConfirm)
	}

	// 落库断言：两条记录，时间倒序追加
	monsters, err := app.store.LoadMonsters(date)
	if err != nil || len(monsters) != 2 {
		t.Fatalf("落库记录 = (%v, %v)，期望 2 条", monsters, err)
	}
	// 历史断言：数量最近使用在前，名称键序置顶
	if got := timedResult.History.NameMonsterMap["月铁"].Counts; len(got) != 2 || got[0] != "26" || got[1] != "30" {
		t.Errorf("历史数量 = %v，期望 [26 30]", got)
	}
	if len(timedResult.History.NameOrder) == 0 || timedResult.History.NameOrder[0] != "月铁" {
		t.Errorf("名称键序首位应为最近保存的 [月铁]，得到 %v", timedResult.History.NameOrder)
	}

	// 更新：改名改数量，历史新增绑定
	updated, err := app.UpdateMonster(date, timedResult.Monster.ID, eliteForm("新月铁", "35"))
	if err != nil {
		t.Fatalf("UpdateMonster 失败: %v", err)
	}
	if updated.Monster.Name != "新月铁" || updated.Monster.Count != 35 || updated.Message != messageEditSuccess {
		t.Errorf("更新结果 = %+v", updated.Monster)
	}
	if _, exists := updated.History.NameMonsterMap["新月铁"]; !exists {
		t.Errorf("更新后历史应包含新名称")
	}

	// 删除：清空后日期文件连带删除
	if err := app.DeleteMonster(date, noTimeResult.Monster.ID); err != nil {
		t.Fatalf("DeleteMonster 失败: %v", err)
	}
	if err := app.DeleteMonster(date, timedResult.Monster.ID); err != nil {
		t.Fatalf("DeleteMonster 失败: %v", err)
	}
	dates, _ := app.store.ListDates()
	if len(dates) != 0 {
		t.Errorf("清空后日期索引 = %v，期望空", dates)
	}
}

func TestApp_RecordValidation(t *testing.T) {
	app := newTestApp(t)
	// 非法数量被拦截且不落库
	if _, err := app.InsertNoTimeRecord("2026-12-09", eliteForm("月铁", "abc")); !errors.Is(err, domain.ErrCountInvalid) {
		t.Errorf("非法数量 err = %v，期望 %v", err, domain.ErrCountInvalid)
	}
	monsters, _ := app.store.LoadMonsters("2026-12-09")
	if len(monsters) != 0 {
		t.Errorf("校验失败不应落库，得到 %v", monsters)
	}
	// 更新不存在的记录返回明确错误
	if _, err := app.UpdateMonster("2026-12-09", "不存在", eliteForm("月铁", "30")); !errors.Is(err, ErrMonsterNotFound) {
		t.Errorf("更新不存在记录 err = %v，期望 %v", err, ErrMonsterNotFound)
	}
}

// #endregion

// #region 账号编排测试

func TestApp_AccountFlow(t *testing.T) {
	app := newTestApp(t)

	// 新增：视图含脱敏账号，无规则不高亮
	if err := app.AddAccount(validAccountForm()); err != nil {
		t.Fatalf("AddAccount 失败: %v", err)
	}
	views, err := app.ListAccounts()
	if err != nil || len(views) != 1 {
		t.Fatalf("ListAccounts = (%v, %v)，期望 1 条", views, err)
	}
	if views[0].MaskedAccount != "138****5678" {
		t.Errorf("脱敏账号 = %q，期望 138****5678", views[0].MaskedAccount)
	}
	if views[0].ExtraHighlighted {
		t.Errorf("未配置高亮规则不应高亮")
	}
	if views[0].Record.UpdatedAt == 0 {
		t.Errorf("保存应刷新高亮锚点 updatedAt")
	}

	// 重复 uid 拦截
	duplicate := validAccountForm()
	duplicate.AccountName = "另一个账号"
	if err := app.AddAccount(duplicate); !errors.Is(err, domain.ErrDuplicateUID) {
		t.Errorf("重复 uid err = %v，期望 %v", err, domain.ErrDuplicateUID)
	}
	// 非法 uid 拦截
	badUID := validAccountForm()
	badUID.UID = "123"
	if err := app.AddAccount(badUID); !errors.Is(err, domain.ErrUIDInvalid) {
		t.Errorf("非法 uid err = %v，期望 %v", err, domain.ErrUIDInvalid)
	}

	// 更新：同 uid 排除自身不判重
	updateValues := validAccountForm()
	updateValues.AccountName = "改名账号"
	if err := app.UpdateAccount(views[0].Record.ID, updateValues); err != nil {
		t.Fatalf("UpdateAccount 失败: %v", err)
	}
	views, _ = app.ListAccounts()
	if views[0].Record.AccountName != "改名账号" {
		t.Errorf("更新后账号名 = %q，期望 改名账号", views[0].Record.AccountName)
	}

	// 删除
	if err := app.DeleteAccount(views[0].Record.ID); err != nil {
		t.Fatalf("DeleteAccount 失败: %v", err)
	}
	views, _ = app.ListAccounts()
	if len(views) != 0 {
		t.Errorf("删除后账号 = %v，期望空", views)
	}
}

// #endregion

// #region 浮窗位置与双进程同步测试

func TestApp_FloatingPositionAndSettings(t *testing.T) {
	app := newTestApp(t)
	app.settings = domain.DefaultSettings()

	if err := app.UpdateFloatingPosition(120, 80); err != nil {
		t.Fatalf("UpdateFloatingPosition 失败: %v", err)
	}
	stored, err := app.store.LoadSettings()
	if err != nil || stored == nil || stored.FloatingX != 120 || stored.FloatingY != 80 {
		t.Fatalf("落库浮窗坐标 = (%+v, %v)，期望 (120, 80)", stored, err)
	}

	// 前端携带旧坐标保存快捷键时，不应覆盖刚拖动的浮窗位置
	stale := domain.DefaultSettings()
	stale.FloatingX = 0
	stale.FloatingY = 0
	if _, err := app.SaveSettings(stale); err != nil {
		t.Fatalf("SaveSettings 失败: %v", err)
	}
	stored, _ = app.store.LoadSettings()
	if stored.FloatingX != 120 || stored.FloatingY != 80 {
		t.Errorf("保存设置后浮窗坐标 = (%d, %d)，期望保持 (120, 80)", stored.FloatingX, stored.FloatingY)
	}

	updated, err := app.SetFloatingClickThrough(true)
	if err != nil || !updated.FloatingClickThrough {
		t.Fatalf("SetFloatingClickThrough = (%+v, %v)，期望开启穿透", updated, err)
	}
	if err := app.ResetFloatingPosition(); err != nil {
		t.Fatalf("ResetFloatingPosition 失败: %v", err)
	}
	stored, _ = app.store.LoadSettings()
	if stored.FloatingX != -1 || stored.FloatingY != -1 || stored.FloatingResetAt <= 0 || stored.HasFloatingPosition {
		t.Errorf("重置后浮窗设置 = (hasPos=%v, %d, %d, %d)，期望 (false, -1, -1, >0)", stored.HasFloatingPosition, stored.FloatingX, stored.FloatingY, stored.FloatingResetAt)
	}
	if !stored.FloatingClickThrough {
		t.Errorf("重置位置不应改变鼠标穿透开关")
	}
}

func TestApp_FloatingPositionNotOverwrittenByMainProcess(t *testing.T) {
	mainApp := newTestApp(t)
	mainApp.settings = domain.DefaultSettings()
	if err := mainApp.store.SaveSettings(mainApp.settings); err != nil {
		t.Fatalf("初始化设置失败: %v", err)
	}
	// 浮窗进程启动后拖动到主屏左侧副屏（负坐标）
	floatingApp := &App{store: mainApp.store, timer: domain.NewTimer(), floatingOnly: true}
	floatingApp.settings = mainApp.currentSettings()
	if err := floatingApp.UpdateFloatingPosition(-1920, 300); err != nil {
		t.Fatalf("浮窗保存位置失败: %v", err)
	}
	// 主进程用启动时的旧内存依次保存设置、切换穿透，均不应覆盖浮窗刚保存的坐标
	if _, err := mainApp.SaveSettings(domain.DefaultSettings()); err != nil {
		t.Fatalf("主进程保存设置失败: %v", err)
	}
	if _, err := mainApp.SetFloatingClickThrough(true); err != nil {
		t.Fatalf("主进程切换穿透失败: %v", err)
	}
	stored, err := mainApp.store.LoadSettings()
	if err != nil || stored == nil {
		t.Fatalf("读取设置失败: %v", err)
	}
	if !stored.HasFloatingPosition || stored.FloatingX != -1920 || stored.FloatingY != 300 {
		t.Errorf("主进程保存后浮窗坐标 = (hasPos=%v, %d, %d)，期望 (true, -1920, 300)", stored.HasFloatingPosition, stored.FloatingX, stored.FloatingY)
	}
}

func TestApp_TimerStateSyncToFloating(t *testing.T) {
	mainApp := newTestApp(t)
	mainApp.settings = domain.DefaultSettings()
	floatingApp := &App{store: mainApp.store, timer: domain.NewTimer(), floatingOnly: true}

	mainApp.TimerStart()
	state := floatingApp.TimerGetState()
	if state.Mode != types.TimerModeRunning {
		t.Fatalf("浮窗读取计时模式 = %q，期望 running", state.Mode)
	}
	runtimeState, err := mainApp.store.LoadTimerState()
	if err != nil || runtimeState == nil || runtimeState.HeartbeatAt <= 0 {
		t.Fatalf("主进程心跳未落盘: (%+v, %v)", runtimeState, err)
	}

	mainApp.TimerPause()
	if got := floatingApp.TimerGetState().Mode; got != types.TimerModePaused {
		t.Errorf("暂停后浮窗读取模式 = %q，期望 paused", got)
	}

	// 表单快照同步：主界面更新名称与数量后，浮窗进程可读取
	formValues := eliteForm("浊水", "27")
	mainApp.SetTimerFormSnapshot(&formValues)
	snapshot := floatingApp.GetFormSnapshot()
	if snapshot == nil || snapshot.Name != "浊水" || snapshot.Count != "27" {
		t.Fatalf("浮窗读取表单快照 = (%+v)，期望 浊水 × 27", snapshot)
	}
	if mainSnapshot := mainApp.GetFormSnapshot(); mainSnapshot == nil || mainSnapshot.Name != "浊水" {
		t.Errorf("主进程读取表单快照 = (%+v)，期望 浊水", mainSnapshot)
	}

	mainApp.SetTimerFormSnapshot(nil)
	if got := floatingApp.GetFormSnapshot(); got != nil {
		t.Errorf("清空快照后浮窗读取 = (%+v)，期望 nil", got)
	}
}

func TestApp_StartTimerBySnapshotGuard(t *testing.T) {
	app := newTestApp(t)
	values := eliteForm("浊水", "27")
	app.SetTimerFormSnapshot(&values)

	if _, err := app.startTimerBySnapshot(); err != nil {
		t.Fatalf("空闲状态开始计时失败: %v", err)
	}
	// 运行中重复开始：拒绝且不清零已计时长
	time.Sleep(15 * time.Millisecond)
	if _, err := app.startTimerBySnapshot(); err == nil || err.Error() != messageTimerAlreadyRunning {
		t.Errorf("运行中重复开始 err = %v，期望 %q", err, messageTimerAlreadyRunning)
	}
	if got := app.TimerGetState().ElapsedMs; got < 15 {
		t.Errorf("重复开始后计时时长被清零: %dms", got)
	}

	app.TimerPause()
	if _, err := app.startTimerBySnapshot(); err == nil || err.Error() != messageTimerPausedCannotStart {
		t.Errorf("暂停中重复开始 err = %v，期望 %q", err, messageTimerPausedCannotStart)
	}
}

func TestApp_SnapshotRestoreAndActiveDate(t *testing.T) {
	app := newTestApp(t)
	values := eliteForm("浊水", "27")
	app.SetTimerFormSnapshot(&values)
	app.SetActiveDate("2026-12-09")

	// 模拟重启：同一存储目录新建实例，应直接从磁盘恢复表单快照与选中日期
	restored := &App{store: app.store, timer: domain.NewTimer()}
	if runtimeState, err := restored.store.LoadTimerState(); err == nil && runtimeState != nil && runtimeState.FormSnapshot != nil {
		restored.formSnapshot = *runtimeState.FormSnapshot
		restored.hasSnapshot = true
		restored.activeDate = runtimeState.ActiveDate
	}
	if !restored.hasSnapshot || restored.formSnapshot.Name != "浊水" {
		t.Fatalf("重启后未恢复表单快照: (%+v, %v)", restored.formSnapshot, restored.hasSnapshot)
	}
	if _, err := restored.TimerStopBySnapshot(); err != nil {
		t.Fatalf("恢复快照后结束记录失败: %v", err)
	}
	monsters, err := restored.store.LoadMonsters("2026-12-09")
	if err != nil || len(monsters) != 1 || monsters[0].Name != "浊水" || monsters[0].Count != 27 {
		t.Errorf("快捷键结束应落库到选中日期 2026-12-09，实际 (%+v, %v)", monsters, err)
	}
}

// failingHotkeyManager 模拟快捷键被占用导致注册失败的管理器
type failingHotkeyManager struct {
	registerCalls int
}

func (m *failingHotkeyManager) Register(map[uint32]string) error {
	m.registerCalls++
	return errors.New("模拟快捷键被占用")
}

func (m *failingHotkeyManager) Close() error { return nil }

func TestApp_SaveSettingsHotkeyRollback(t *testing.T) {
	app := newTestApp(t)
	original := domain.DefaultSettings()
	if err := app.store.SaveSettings(original); err != nil {
		t.Fatalf("预置设置失败: %v", err)
	}
	app.settings = original
	manager := &failingHotkeyManager{}
	app.hotkeys = manager

	next := domain.DefaultSettings()
	next.Hotkeys[types.HotkeyActionTimerStart] = "Alt+F9"
	if _, err := app.SaveSettings(next); err == nil {
		t.Fatal("热键注册失败时 SaveSettings 应返回错误")
	}
	if got := app.currentSettings().Hotkeys[types.HotkeyActionTimerStart]; got != "Ctrl+F1" {
		t.Errorf("注册失败后内存开始快捷键 = %q，期望回滚为 Ctrl+F1", got)
	}
	stored, err := app.store.LoadSettings()
	if err != nil || stored == nil || stored.Hotkeys[types.HotkeyActionTimerStart] != "Ctrl+F1" {
		t.Errorf("注册失败后磁盘设置不应被污染: (%+v, %v)", stored, err)
	}
	if manager.registerCalls != 2 {
		t.Errorf("应尝试注册新热键并恢复旧热键（共 2 次），实际 %d 次", manager.registerCalls)
	}
}

func TestApp_HotkeyResetAction(t *testing.T) {
	app := newTestApp(t)
	app.startTimer()
	if app.timer.State().Mode != types.TimerModeRunning {
		t.Fatal("预置运行状态失败")
	}
	app.handleHotkeyAction(hotkey.ActionTimerReset)
	state := app.timer.State()
	if state.Mode != types.TimerModeIdle || state.ElapsedMs != 0 {
		t.Errorf("重置后计时状态 = %+v，期望 idle 且归零", state)
	}
}

func TestApp_HotkeyToggleWorldAction(t *testing.T) {
	app := newTestApp(t)
	app.SetTimerFormSnapshot(&types.MonsterFormValues{
		Name:             "浊水",
		Count:            "26",
		Type:             types.MonsterTypeElite,
		IsInCurrentWorld: true,
	})
	app.handleHotkeyAction(hotkey.ActionToggleWorld)
	values, ok := app.readSnapshot()
	if !ok || values.IsInCurrentWorld {
		t.Errorf("第一次切换后快照 = (%+v, %v)，期望本世界为否", values, ok)
	}
	app.handleHotkeyAction(hotkey.ActionToggleWorld)
	values, _ = app.readSnapshot()
	if !values.IsInCurrentWorld {
		t.Errorf("第二次切换后快照 = %+v，期望本世界为是", values)
	}
}

func TestApp_HotkeyToggleMainWindowAction(t *testing.T) {
	originalHide, originalShow := hideAppWindow, showAppWindow
	originalMinimised := isAppWindowMinimised
	hideCount, showCount := 0, 0
	minimised := false
	hideAppWindow = func(context.Context) { hideCount++ }
	showAppWindow = func(context.Context) { showCount++ }
	isAppWindowMinimised = func(context.Context) bool { return minimised }
	defer func() {
		hideAppWindow = originalHide
		showAppWindow = originalShow
		isAppWindowMinimised = originalMinimised
	}()
	app := newTestApp(t)
	app.settings = domain.DefaultSettings()
	app.ctx = context.Background()

	// 可见状态下触发：隐藏至托盘并置位标记
	app.handleHotkeyAction(hotkey.ActionToggleMainWindow)
	if hideCount != 1 || showCount != 0 {
		t.Errorf("可见时触发应隐藏 1 次且不显示，得到 hide=%d show=%d", hideCount, showCount)
	}
	if !app.mainWindowHidden.Load() {
		t.Error("隐藏后可见性标记应为 true")
	}

	// 隐藏状态下触发：恢复显示并清除标记
	app.handleHotkeyAction(hotkey.ActionToggleMainWindow)
	if hideCount != 1 || showCount != 1 {
		t.Errorf("隐藏中触发应显示 1 次且不重复隐藏，得到 hide=%d show=%d", hideCount, showCount)
	}
	if app.mainWindowHidden.Load() {
		t.Error("显示后可见性标记应为 false")
	}

	// 标记可见但实际最小化：视为不可见，触发走恢复显示
	minimised = true
	app.handleHotkeyAction(hotkey.ActionToggleMainWindow)
	if showCount != 2 {
		t.Errorf("最小化视为不可见，触发应显示，得到 show=%d", showCount)
	}
	if hideCount != 1 {
		t.Errorf("最小化状态下不应再走隐藏，得到 hide=%d", hideCount)
	}
}

func TestResolveWebviewDataPath(t *testing.T) {
	mainPath := resolveWebviewDataPath(false)
	floatingPath := resolveWebviewDataPath(true)
	if mainPath == "" || floatingPath == "" {
		t.Fatal("WebView2 数据目录不应为空")
	}
	if mainPath == floatingPath {
		t.Errorf("主进程与浮窗进程的 WebView2 数据目录必须隔离，实际均为 %q", mainPath)
	}
}

func TestWindowOptionsFor(t *testing.T) {
	floatingOptions := windowOptionsFor(true)
	if floatingOptions.Width != floatingWindowWidth || floatingOptions.Height != 240 {
		t.Errorf("浮窗尺寸 = %dx%d，期望 340x240", floatingOptions.Width, floatingOptions.Height)
	}
	if !floatingOptions.Frameless || !floatingOptions.DisableResize {
		t.Errorf("浮窗应为无边框且禁止缩放: %+v", floatingOptions)
	}
	mainOptions := windowOptionsFor(false)
	if mainOptions.Width != windowWidth || mainOptions.Height != windowHeight || mainOptions.Frameless {
		t.Errorf("主窗口参数异常: %+v", mainOptions)
	}
}

// #endregion

// #region 导入合并集成测试

func TestApp_ApplyChudiImport_MergesWithLocalData(t *testing.T) {
	app := newTestApp(t)
	const existingDate = "2026-12-10"
	if err := app.store.SaveMonsters(existingDate, []types.Monster{
		{ID: "local-1", Name: "月铁", Count: 30, Type: types.MonsterTypeElite},
	}); err != nil {
		t.Fatalf("预置本地记录失败: %v", err)
	}
	if err := app.store.SaveHistory(types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{
			"月铁": {Type: types.MonsterTypeElite, Counts: []string{"26", "30"}},
		},
		NameOrder: []string{"月铁"},
	}); err != nil {
		t.Fatalf("预置本地历史失败: %v", err)
	}
	incoming := types.ChudiTransferData{
		Dates: []string{existingDate, "2026-12-11"},
		Files: map[string][]types.Monster{
			existingDate: {{ID: "remote-1", Name: "浊水", Count: 11, Type: types.MonsterTypeElite}},
			"2026-12-11": {{ID: "remote-2", Name: "弓萨", Count: 26, Type: types.MonsterTypeElite}},
		},
		History: types.HistoryState{
			NameMonsterMap: types.NameMonsterMap{
				"弓萨": {Type: types.MonsterTypeElite, Counts: []string{"26"}},
			},
			NameOrder: []string{"弓萨"},
		},
	}
	if _, err := app.ApplyChudiImport(incoming); err != nil {
		t.Fatalf("ApplyChudiImport 失败: %v", err)
	}
	// 本地已存在日期保留当前记录
	existingRecords, err := app.store.LoadMonsters(existingDate)
	if err != nil || len(existingRecords) != 1 || existingRecords[0].ID != "local-1" {
		t.Errorf("已存在日期应保留本地记录，得到 (%+v, %v)", existingRecords, err)
	}
	// 缺失日期补充导入记录
	newRecords, err := app.store.LoadMonsters("2026-12-11")
	if err != nil || len(newRecords) != 1 || newRecords[0].ID != "remote-2" {
		t.Errorf("缺失日期应补充导入记录，得到 (%+v, %v)", newRecords, err)
	}
	// 名称历史补充缺失名称，且不覆盖已有名称
	history, err := app.store.LoadHistory()
	if err != nil {
		t.Fatalf("读取历史失败: %v", err)
	}
	if _, ok := history.NameMonsterMap["弓萨"]; !ok {
		t.Errorf("导入后应补充缺失名称「弓萨」")
	}
	if got := history.NameMonsterMap["月铁"].Counts; len(got) != 2 || got[0] != "26" || got[1] != "30" {
		t.Errorf("本地已有名称数量不应被覆盖，得到 %v", got)
	}
}

func TestApp_ApplyGuajidiImport_MergesByUID(t *testing.T) {
	app := newTestApp(t)
	if err := app.store.SaveAccounts([]types.AccountRecord{
		{ID: "local-a", UID: "123456789", AccountName: "本地账号"},
	}); err != nil {
		t.Fatalf("预置本地账号失败: %v", err)
	}
	incoming := types.GuajidiTransferData{
		Accounts: []types.AccountRecord{
			{ID: "remote-dup", UID: "123456789", AccountName: "远端重复", Account: "13800000000", Password: "pwd"},
			{ID: "remote-new", UID: "987654321", AccountName: "远端新增", Account: "13900000000", Password: "pwd"},
		},
	}
	if _, err := app.ApplyGuajidiImport(incoming); err != nil {
		t.Fatalf("ApplyGuajidiImport 失败: %v", err)
	}
	accounts, err := app.store.ListAccounts()
	if err != nil || len(accounts) != 2 {
		t.Fatalf("合并后账号数 = (%v, %v)，期望 2 个", accounts, err)
	}
	if accounts[0].ID != "local-a" || accounts[1].UID != "987654321" {
		t.Errorf("同 uid 应保留本地账号并补充新 uid，得到 %+v", accounts)
	}
}

// #endregion
