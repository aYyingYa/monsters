package storage

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"monster-wails/internal/types"
)

// #region 测试构造

// newTestStore 创建临时目录存储
func newTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("创建测试存储失败: %v", err)
	}
	return store
}

// sampleMonster 样例怪物记录
func sampleMonster(id string) types.Monster {
	return types.Monster{
		ID: id, Name: "月铁", Count: 30,
		Type: types.MonsterTypeElite, IsInCurrentWorld: true,
		Time: 1700000000000, UsedTime: 5000,
	}
}

// #endregion

// #region 怪物记录存取测试

func TestStore_MonsterRoundTrip(t *testing.T) {
	store := newTestStore(t)
	const date = "2026-12-09"
	// 空日期读取返回空数组
	monsters, err := store.LoadMonsters(date)
	if err != nil || len(monsters) != 0 {
		t.Errorf("空日期读取 = (%v, %v)，期望空数组", monsters, err)
	}
	// 保存后可读回
	if err := store.SaveMonsters(date, []types.Monster{sampleMonster("a")}); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	monsters, err = store.LoadMonsters(date)
	if err != nil || len(monsters) != 1 || monsters[0].ID != "a" {
		t.Errorf("读取 = (%v, %v)，期望 1 条 id=a", monsters, err)
	}
	// 日期进入索引
	dates, err := store.ListDates()
	if err != nil || len(dates) != 1 || dates[0] != date {
		t.Errorf("日期索引 = (%v, %v)，期望 [%s]", dates, err, date)
	}
	// 保存空数组：文件删除且移出索引（与 React 版语义一致）
	if err := store.SaveMonsters(date, []types.Monster{}); err != nil {
		t.Fatalf("清空保存失败: %v", err)
	}
	dates, _ = store.ListDates()
	if len(dates) != 0 {
		t.Errorf("清空后日期索引应为空，得到 %v", dates)
	}
}

func TestStore_EnsureDateIdempotent(t *testing.T) {
	store := newTestStore(t)
	const date = "2026-12-09"
	for i := 0; i < 2; i++ {
		if err := store.EnsureDate(date); err != nil {
			t.Fatalf("EnsureDate 失败: %v", err)
		}
	}
	dates, _ := store.ListDates()
	if len(dates) != 1 {
		t.Errorf("重复 EnsureDate 后索引 = %v，期望仅 1 条", dates)
	}
}

// #endregion

// #region 历史与账号存取测试

func TestStore_HistoryRoundTrip(t *testing.T) {
	store := newTestStore(t)
	// 首次启动（无 history.json）返回系统内置初始名称与数量
	state, err := store.LoadHistory()
	if err != nil || len(state.NameMonsterMap) == 0 {
		t.Fatalf("首次启动应加载内置初始历史，得到 (%+v, %v)", state, err)
	}
	if _, ok := state.NameMonsterMap["浊水"]; !ok {
		t.Errorf("内置初始历史应包含「浊水」")
	}
	// 保存用户自定义历史后读回，键序保持且不混入内置项
	state = types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{
			"月铁": {Type: types.MonsterTypeElite, Counts: []string{"30", "26"}},
		},
		NameOrder: []string{"月铁"},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{},
			NameByType:  map[types.MonsterType]string{types.MonsterTypeElite: "月铁"},
		},
	}
	if err := store.SaveHistory(state); err != nil {
		t.Fatalf("保存历史失败: %v", err)
	}
	loaded, err := store.LoadHistory()
	if err != nil {
		t.Fatalf("读取历史失败: %v", err)
	}
	// 合并规则：用户名称保持在键序首位，内置缺失名称追加到末尾
	if len(loaded.NameOrder) <= 1 || loaded.NameOrder[0] != "月铁" {
		t.Errorf("合并后用户名称应置顶，键序 = %v", loaded.NameOrder)
	}
	if _, ok := loaded.NameMonsterMap["浊水"]; !ok {
		t.Errorf("合并后应包含内置名称「浊水」")
	}
	if loaded.FormDefaults.NameByType[types.MonsterTypeElite] != "月铁" {
		t.Errorf("用户已设置的级联默认值不应被覆盖: %+v", loaded.FormDefaults)
	}
	// 已有名称合并数量时保留用户数量在前，内置缺失数量补充在后
	state.NameMonsterMap["浊水"] = types.MonsterHistoryRecord{Type: types.MonsterTypeElite, Counts: []string{"99"}}
	state.NameOrder = []string{"月铁", "浊水"}
	if err := store.SaveHistory(state); err != nil {
		t.Fatalf("保存含浊水的历史失败: %v", err)
	}
	merged, err := store.LoadHistory()
	if err != nil {
		t.Fatalf("读取合并历史失败: %v", err)
	}
	zhuoShuiCounts := merged.NameMonsterMap["浊水"].Counts
	if len(zhuoShuiCounts) < 2 || zhuoShuiCounts[0] != "99" {
		t.Errorf("已有名称数量应保留用户值在前并合并内置数量，得到 %v", zhuoShuiCounts)
	}
}

func TestStore_AccountsRoundTrip(t *testing.T) {
	store := newTestStore(t)
	accounts, err := store.ListAccounts()
	if err != nil || len(accounts) != 0 {
		t.Errorf("空账号读取 = (%v, %v)", accounts, err)
	}
	record := types.AccountRecord{
		ID: "a1", UID: "123456789", AccountName: "测试",
		Account: "13812345678", Password: "secret", UpdatedAt: 1700000000000,
	}
	if err := store.SaveAccounts([]types.AccountRecord{record}); err != nil {
		t.Fatalf("保存账号失败: %v", err)
	}
	accounts, err = store.ListAccounts()
	if err != nil || len(accounts) != 1 || accounts[0].UID != "123456789" {
		t.Errorf("账号读取 = (%v, %v)", accounts, err)
	}
}

// #endregion

// #region 计时器运行时状态存取测试

func TestStore_TimerStateRoundTrip(t *testing.T) {
	store := newTestStore(t)
	empty, err := store.LoadTimerState()
	if err != nil || empty != nil {
		t.Errorf("空计时状态读取 = (%+v, %v)，期望 (nil, nil)", empty, err)
	}
	saved := types.TimerRuntimeState{
		TimerState: types.TimerState{
			Mode:       types.TimerModeRunning,
			ElapsedMs:  1500,
			SnapshotAt: 1720000000000,
		},
		HeartbeatAt: 1720000002000,
	}
	if err := store.SaveTimerState(saved); err != nil {
		t.Fatalf("保存计时状态失败: %v", err)
	}
	loaded, err := store.LoadTimerState()
	if err != nil || loaded == nil {
		t.Fatalf("读取计时状态 = (%+v, %v)", loaded, err)
	}
	if *loaded != saved {
		t.Errorf("计时状态读回 = %+v，期望 %+v", *loaded, saved)
	}
}

// TestStore_TimerStateConcurrentReadWrite 模拟浮窗进程高频读取 timer_state.json 时主进程连续覆写快照
func TestStore_TimerStateConcurrentReadWrite(t *testing.T) {
	store := newTestStore(t)
	statePath := filepath.Join(store.rootDir, timerStateFileName)
	if err := store.SaveTimerState(types.TimerRuntimeState{ActiveDate: "2026-12-10"}); err != nil {
		t.Fatalf("初始写入失败: %v", err)
	}
	stopCh := make(chan struct{})
	var readerWG sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		readerWG.Add(1)
		go func() {
			defer readerWG.Done()
			for {
				select {
				case <-stopCh:
					return
				default:
					if _, err := readJSON[types.TimerRuntimeState](statePath); err != nil {
						t.Errorf("并发读取失败: %v", err)
						return
					}
				}
			}
		}()
	}
	const totalWrites = 50
	for index := 0; index < totalWrites; index++ {
		world := index%2 == 0
		err := store.SaveTimerState(types.TimerRuntimeState{
			ActiveDate: fmt.Sprintf("2026-12-%02d", index+1),
			FormSnapshot: &types.MonsterFormValues{
				Name:             "月铁",
				Count:            "30",
				Type:             types.MonsterTypeElite,
				IsInCurrentWorld: world,
			},
		})
		if err != nil {
			t.Fatalf("第 %d 次并发覆写失败: %v", index, err)
		}
	}
	close(stopCh)
	readerWG.Wait()
	finalState, err := store.LoadTimerState()
	if err != nil || finalState == nil || finalState.FormSnapshot == nil {
		t.Fatalf("最终读取失败: (%+v, %v)", finalState, err)
	}
	if finalState.ActiveDate != "2026-12-50" || finalState.FormSnapshot.IsInCurrentWorld {
		t.Errorf("最终状态不一致: %+v", finalState)
	}
}

// #endregion

// #region 历史记录空值序列化测试

func TestLoadHistory_FreshStoreSerializesEmptyCollectionsNotNull(t *testing.T) {
	store := newTestStore(t)
	state, err := store.LoadHistory()
	if err != nil {
		t.Fatalf("空目录加载历史失败: %v", err)
	}
	if state.NameMonsterMap == nil || state.NameOrder == nil || state.DishItems == nil ||
		state.FormDefaults.CountByName == nil || state.FormDefaults.NameByType == nil {
		t.Fatalf("空目录历史存在 nil 集合: %+v", state)
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("序列化历史失败: %v", err)
	}
	if strings.Contains(string(encoded), ":null") {
		t.Errorf("序列化结果包含 null 集合，会导致前端 filter/map 崩溃: %s", string(encoded))
	}
}

// #endregion
