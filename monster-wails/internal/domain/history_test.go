package domain

import (
	"testing"

	"monster-wails/internal/types"
)

// #region 测试常量与构造

const (
	// eliteName 精英怪名称
	eliteName = "月铁"
	// newEliteName 改名后的精英怪名称
	newEliteName = "新月铁"
	// normalName 小怪名称
	normalName = "小蜘蛛"
	// countFirst 数量历史第一项
	countFirst = "26"
	// countSecond 数量历史第二项
	countSecond = "30"
)

// emptyHistoryState 空历史状态
func emptyHistoryState() types.HistoryState {
	return types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{},
		NameOrder:      []string{},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{},
			NameByType:  map[types.MonsterType]string{},
		},
	}
}

// sampleHistoryState 样例历史状态：月铁（精英，26/30）+ 小蜘蛛（小怪，100）
func sampleHistoryState() types.HistoryState {
	return types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{
			eliteName:  {Type: types.MonsterTypeElite, Counts: []string{countSecond, countFirst}},
			normalName: {Type: types.MonsterTypeDefault, Counts: []string{"100"}},
		},
		NameOrder: []string{eliteName, normalName},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{},
			NameByType:  map[types.MonsterType]string{},
		},
	}
}

// #endregion

// #region 历史操作测试（与 src/hooks/useMonsterHistory.test.ts 对齐）

func TestSaveMonsterHistory_MergeCountsDedupeLatestFirst(t *testing.T) {
	state := emptyHistoryState()
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countSecond)
	// 重复数量应去重并提到最前
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)
	got := state.NameMonsterMap[eliteName].Counts
	want := []string{countFirst, countSecond}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("counts = %v，期望 %v", got, want)
	}
}

func TestSaveMonsterHistory_UsedNameMovesToFront(t *testing.T) {
	state := emptyHistoryState()
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)
	state = SaveMonsterHistory(state, newEliteName, types.MonsterTypeElite, countFirst)
	// 再次使用首个名称，应被提到最前
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countSecond)
	if len(state.NameOrder) != 2 || state.NameOrder[0] != eliteName || state.NameOrder[1] != newEliteName {
		t.Errorf("NameOrder = %v，期望 [%s %s]", state.NameOrder, eliteName, newEliteName)
	}
}

func TestUpdateMonsterRecord_RenameRemovesOldKey(t *testing.T) {
	state := SaveMonsterHistory(emptyHistoryState(), eliteName, types.MonsterTypeElite, countFirst)
	state = SaveMonsterHistory(state, normalName, types.MonsterTypeDefault, "100")
	state = UpdateMonsterRecord(state, eliteName, newEliteName, []string{countSecond, countFirst})
	if _, exists := state.NameMonsterMap[eliteName]; exists {
		t.Errorf("改名后旧键 %s 应被删除", eliteName)
	}
	record := state.NameMonsterMap[newEliteName]
	if record.Type != types.MonsterTypeElite || len(record.Counts) != 2 || record.Counts[0] != countSecond {
		t.Errorf("新记录 = %+v，期望类型 %s 数量 [%s %s]", record, types.MonsterTypeElite, countSecond, countFirst)
	}
	if len(state.NameOrder) != 2 || state.NameOrder[0] != newEliteName || state.NameOrder[1] != normalName {
		t.Errorf("编辑保存后名称应按上次保存时间置顶，NameOrder = %v", state.NameOrder)
	}
}

func TestUpdateMonsterRecord_MissingRecordNoop(t *testing.T) {
	state := emptyHistoryState()
	next := UpdateMonsterRecord(state, "不存在", newEliteName, []string{countFirst})
	if len(next.NameMonsterMap) != 0 {
		t.Errorf("原记录不存在时不应产生变更，得到 %v", next.NameMonsterMap)
	}
}

func TestMergeHistoryState_BaseWinsAndMergesCounts(t *testing.T) {
	base := sampleHistoryState()
	base.FormDefaults.NameByType[types.MonsterTypeElite] = eliteName
	incoming := types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{
			eliteName: {Type: types.MonsterTypeDefault, Counts: []string{"99", countFirst}},
			"新名称":     {Type: types.MonsterTypeElite, Counts: []string{"10"}},
		},
		NameOrder: []string{eliteName, "新名称"},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{eliteName: "99", "新名称": "10"},
			NameByType:  map[types.MonsterType]string{types.MonsterTypeElite: "新名称"},
		},
	}
	merged := MergeHistoryState(base, incoming)
	if got := merged.NameMonsterMap[eliteName]; got.Type != types.MonsterTypeElite || len(got.Counts) != 3 || got.Counts[0] != countSecond || got.Counts[2] != "99" {
		t.Errorf("已存在名称应保留 base 类型与数量并补充缺失数量，得到 %+v", got)
	}
	if len(merged.NameOrder) != 3 || merged.NameOrder[2] != "新名称" {
		t.Errorf("缺失名称应追加到键序末尾，得到 %v", merged.NameOrder)
	}
	if merged.FormDefaults.NameByType[types.MonsterTypeElite] != eliteName || merged.FormDefaults.CountByName[eliteName] != "99" {
		t.Errorf("默认值应保留 base 已设置项并补齐缺失项，得到 %+v", merged.FormDefaults)
	}
}

func TestRemoveMonsterRecord_RemovesWholeRecord(t *testing.T) {
	state := SaveMonsterHistory(emptyHistoryState(), eliteName, types.MonsterTypeElite, countFirst)
	state = RemoveMonsterRecord(state, eliteName)
	if _, exists := state.NameMonsterMap[eliteName]; exists {
		t.Errorf("删除后键 %s 应不存在", eliteName)
	}
	if len(state.NameOrder) != 0 {
		t.Errorf("删除后键序应为空，得到 %v", state.NameOrder)
	}
}

func TestUpdateCount_ReplaceAndDedupe(t *testing.T) {
	state := emptyHistoryState()
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countSecond)
	// 把 26 改为已有的 30，替换后整体去重应只剩一个 30
	state = UpdateCount(state, eliteName, countFirst, countSecond)
	got := state.NameMonsterMap[eliteName].Counts
	if len(got) != 1 || got[0] != countSecond {
		t.Errorf("counts = %v，期望 [%s]", got, countSecond)
	}
}

func TestRemoveCount(t *testing.T) {
	state := emptyHistoryState()
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countSecond)
	state = RemoveCount(state, eliteName, countSecond)
	got := state.NameMonsterMap[eliteName].Counts
	if len(got) != 1 || got[0] != countFirst {
		t.Errorf("counts = %v，期望 [%s]", got, countFirst)
	}
}

// #endregion

// #region 级联解析测试（与 src/utils/formDefaults.test.ts 对齐）

func TestResolveDefaultName(t *testing.T) {
	state := sampleHistoryState()
	// 默认值存在且类型匹配
	state.FormDefaults.NameByType[types.MonsterTypeElite] = eliteName
	if got := resolveDefaultName(types.MonsterTypeElite, state.FormDefaults, state.NameMonsterMap); got != eliteName {
		t.Errorf("resolveDefaultName() = %q，期望 %q", got, eliteName)
	}
	// 默认值悬空（已删除）不生效
	state.FormDefaults.NameByType[types.MonsterTypeElite] = "已删除的名称"
	if got := resolveDefaultName(types.MonsterTypeElite, state.FormDefaults, state.NameMonsterMap); got != "" {
		t.Errorf("悬空默认值应返回空串，得到 %q", got)
	}
	// 无默认值时即使该类型有最近使用记录也返回空串（两套概念互不混用）
	if got := resolveDefaultName(types.MonsterTypeDefault, state.FormDefaults, state.NameMonsterMap); got != "" {
		t.Errorf("无默认值应返回空串，得到 %q", got)
	}
}

func TestResolveCascadeName(t *testing.T) {
	state := sampleHistoryState()
	// 有默认值时返回默认值
	state.FormDefaults.NameByType[types.MonsterTypeElite] = newEliteName
	state.NameMonsterMap[newEliteName] = types.MonsterHistoryRecord{Type: types.MonsterTypeElite, Counts: []string{"35"}}
	result := resolveCascadeName(types.MonsterTypeElite, state)
	if result.value != newEliteName || !result.fromDefault {
		t.Errorf("resolveCascadeName() = %+v，期望默认值 %q", result, newEliteName)
	}
	// 无默认值时回退到该类型最近使用名称（键序第一）
	delete(state.FormDefaults.NameByType, types.MonsterTypeElite)
	result = resolveCascadeName(types.MonsterTypeDefault, state)
	if result.value != normalName || result.fromDefault {
		t.Errorf("resolveCascadeName() = %+v，期望最近使用值 %q", result, normalName)
	}
	// 该类型无任何记录时返回空串
	result = resolveCascadeName(types.MonsterTypeDefault, emptyHistoryState())
	if result.value != "" {
		t.Errorf("无记录应返回空串，得到 %q", result.value)
	}
}

func TestResolveCascadeCount(t *testing.T) {
	state := sampleHistoryState()
	// 有默认值时返回默认值
	state.FormDefaults.CountByName[eliteName] = "99"
	result := resolveCascadeCount(eliteName, state)
	if result.value != "99" || !result.fromDefault {
		t.Errorf("resolveCascadeCount() = %+v，期望默认值 99", result)
	}
	// 无默认值时回退到数量历史首位（最近使用）
	delete(state.FormDefaults.CountByName, eliteName)
	result = resolveCascadeCount(eliteName, state)
	if result.value != countSecond || result.fromDefault {
		t.Errorf("resolveCascadeCount() = %+v，期望最近使用值 %s", result, countSecond)
	}
	// 名称无记录时返回空串
	result = resolveCascadeCount("未知", state)
	if result.value != "" {
		t.Errorf("无记录应返回空串，得到 %q", result.value)
	}
}

// #endregion

// #region 级联动作与 toast 测试

func TestCascadeOnTypeChange_ToastText(t *testing.T) {
	state := sampleHistoryState()
	// 默认值场景：名称与数量均来自默认值
	state.FormDefaults.NameByType[types.MonsterTypeElite] = eliteName
	state.FormDefaults.CountByName[eliteName] = countFirst
	result := CascadeOnTypeChange(state, types.MonsterTypeElite)
	wantToast := "已切换为默认名称：月铁，已切换为默认数量：26"
	if result.ToastText != wantToast {
		t.Errorf("ToastText = %q，期望 %q", result.ToastText, wantToast)
	}
	if result.Name != eliteName || result.Count != countFirst {
		t.Errorf("级联值 = (%q, %q)，期望 (%q, %q)", result.Name, result.Count, eliteName, countFirst)
	}
	// 最近使用场景
	delete(state.FormDefaults.NameByType, types.MonsterTypeElite)
	delete(state.FormDefaults.CountByName, eliteName)
	result = CascadeOnTypeChange(state, types.MonsterTypeElite)
	wantToast = "已切换为最近使用名称：月铁，已切换为最近使用数量：30"
	if result.ToastText != wantToast {
		t.Errorf("ToastText = %q，期望 %q", result.ToastText, wantToast)
	}
	// 无任何记录场景：toast 为空串
	result = CascadeOnTypeChange(emptyHistoryState(), types.MonsterTypeElite)
	if result.ToastText != "" || result.Name != "" || result.Count != "" {
		t.Errorf("空历史应全部为空，得到 %+v", result)
	}
}

func TestCascadeOnNameSelect(t *testing.T) {
	state := sampleHistoryState()
	// 有绑定记录：回填类型与级联数量
	result := CascadeOnNameSelect(state, eliteName)
	if result.Type != types.MonsterTypeElite || result.Count != countSecond {
		t.Errorf("级联结果 = %+v，期望类型 %s 数量 %s", result, types.MonsterTypeElite, countSecond)
	}
	if result.ToastText != "已切换为最近使用数量：30" {
		t.Errorf("ToastText = %q，期望最近使用数量提示", result.ToastText)
	}
	// 无绑定记录：Type 为空串，前端据此不应用回填
	result = CascadeOnNameSelect(state, "未知")
	if result.Type != "" || result.ToastText != "" {
		t.Errorf("无记录应返回空 Type 与空 toast，得到 %+v", result)
	}
}

// #endregion
