package main

import (
	"errors"
	"testing"
	"time"

	"monster-wails/internal/domain"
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
	if len(timedResult.History.NameOrder) != 1 || timedResult.History.NameOrder[0] != "月铁" {
		t.Errorf("名称键序 = %v，期望 [月铁]", timedResult.History.NameOrder)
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
	if stored.FloatingX != -1 || stored.FloatingY != -1 || stored.FloatingResetAt <= 0 {
		t.Errorf("重置后浮窗设置 = (%d, %d, %d)，期望 (-1, -1, >0)", stored.FloatingX, stored.FloatingY, stored.FloatingResetAt)
	}
	if !stored.FloatingClickThrough {
		t.Errorf("重置位置不应改变鼠标穿透开关")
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
