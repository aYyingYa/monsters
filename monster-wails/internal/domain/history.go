// Package domain 承载 Monster 全部业务规则（级联、高亮、统计、脱敏、校验、计时器），
// 与 React 版 src/utils、src/hooks 中的纯逻辑一一对应，前端仅做渲染。
package domain

import (
	"monster-wails/internal/types"
)

// #region 级联提示文案常量

const (
	// cascadeNameDefaultPrefix 级联默认名称 toast 前缀
	cascadeNameDefaultPrefix = "已切换为默认名称："
	// cascadeNameRecentPrefix 级联最近使用名称 toast 前缀
	cascadeNameRecentPrefix = "已切换为最近使用名称："
	// cascadeCountDefaultPrefix 级联默认数量 toast 前缀
	cascadeCountDefaultPrefix = "已切换为默认数量："
	// cascadeCountRecentPrefix 级联最近使用数量 toast 前缀
	cascadeCountRecentPrefix = "已切换为最近使用数量："
	// cascadeToastJoiner 名称与数量 toast 片段连接符
	cascadeToastJoiner = "，"
)

// #endregion

// #region 历史映射纯操作

// mergeCounts 合并数量历史：本次数量提到最前，并去掉旧值中的重复项
func mergeCounts(existing *types.MonsterHistoryRecord, count string) []string {
	if existing == nil {
		return []string{count}
	}
	next := []string{count}
	for _, historyCount := range existing.Counts {
		if historyCount != count {
			next = append(next, historyCount)
		}
	}
	return next
}

// replaceCount 替换数量历史中的指定项并整体去重（保持原顺序）
func replaceCount(counts []string, oldCount, newCount string) []string {
	seen := make(map[string]struct{}, len(counts))
	next := make([]string, 0, len(counts))
	for _, historyCount := range counts {
		value := historyCount
		if value == oldCount {
			value = newCount
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		next = append(next, value)
	}
	return next
}

// omitFromOrder 从键序中移除指定名称（不可变）
func omitFromOrder(order []string, name string) []string {
	next := make([]string, 0, len(order))
	for _, item := range order {
		if item != name {
			next = append(next, item)
		}
	}
	return next
}

// cloneMap 复制名称映射，避免共享底层数据被调用方篡改
func cloneMap(source types.NameMonsterMap) types.NameMonsterMap {
	next := make(types.NameMonsterMap, len(source))
	for key, value := range source {
		next[key] = value
	}
	return next
}

// SaveMonsterHistory 保存名称与属性的绑定关系：名称按最近使用置顶，数量历史去重合并
func SaveMonsterHistory(state types.HistoryState, name string, monsterType types.MonsterType, count string) types.HistoryState {
	var existing *types.MonsterHistoryRecord
	if record, ok := state.NameMonsterMap[name]; ok {
		existing = &record
	}
	nextMap := cloneMap(state.NameMonsterMap)
	nextMap[name] = types.MonsterHistoryRecord{
		Type:   monsterType,
		Counts: mergeCounts(existing, count),
	}
	return types.HistoryState{
		NameMonsterMap: nextMap,
		// 本次名称置顶，其余键保持原相对顺序，键序即最近使用顺序
		NameOrder:    append([]string{name}, omitFromOrder(state.NameOrder, name)...),
		FormDefaults: state.FormDefaults,
	}
}

// SetDefaultName 设置指定类型的默认怪物名称
func SetDefaultName(state types.HistoryState, monsterType types.MonsterType, name string) types.HistoryState {
	nextByType := make(map[types.MonsterType]string, len(state.FormDefaults.NameByType)+1)
	for key, value := range state.FormDefaults.NameByType {
		nextByType[key] = value
	}
	nextByType[monsterType] = name
	return types.HistoryState{
		NameMonsterMap: state.NameMonsterMap,
		NameOrder:      state.NameOrder,
		FormDefaults: types.FormDefaults{
			CountByName: state.FormDefaults.CountByName,
			NameByType:  nextByType,
		},
	}
}

// SetDefaultCount 设置指定名称的默认怪物数量
func SetDefaultCount(state types.HistoryState, name, count string) types.HistoryState {
	nextByName := make(map[string]string, len(state.FormDefaults.CountByName)+1)
	for key, value := range state.FormDefaults.CountByName {
		nextByName[key] = value
	}
	nextByName[name] = count
	return types.HistoryState{
		NameMonsterMap: state.NameMonsterMap,
		NameOrder:      state.NameOrder,
		FormDefaults: types.FormDefaults{
			CountByName: nextByName,
			NameByType:  state.FormDefaults.NameByType,
		},
	}
}

// UpdateMonsterRecord 更新名称记录（支持改名与数量列表整体替换，类型沿用原记录）。
// 原记录不存在时不做任何事，提前捕获异常数据。
func UpdateMonsterRecord(state types.HistoryState, oldName, name string, counts []string) types.HistoryState {
	existing, ok := state.NameMonsterMap[oldName]
	if !ok {
		return state
	}
	nextMap := cloneMap(state.NameMonsterMap)
	delete(nextMap, oldName)
	nextMap[name] = types.MonsterHistoryRecord{Type: existing.Type, Counts: counts}
	// 键序：移除旧名后把新名放到末尾（与 JS 对象 delete 后重新赋值同名家移到末尾一致）
	nextOrder := omitFromOrder(omitFromOrder(state.NameOrder, oldName), name)
	nextOrder = append(nextOrder, name)
	return types.HistoryState{
		NameMonsterMap: nextMap,
		NameOrder:      nextOrder,
		FormDefaults:   state.FormDefaults,
	}
}

// RemoveMonsterRecord 删除名称记录（连带其数量历史）
func RemoveMonsterRecord(state types.HistoryState, name string) types.HistoryState {
	nextMap := cloneMap(state.NameMonsterMap)
	delete(nextMap, name)
	return types.HistoryState{
		NameMonsterMap: nextMap,
		NameOrder:      omitFromOrder(state.NameOrder, name),
		FormDefaults:   state.FormDefaults,
	}
}

// UpdateCount 更新指定名称的某个数量项（替换后整体去重，保持原顺序）
func UpdateCount(state types.HistoryState, name, oldCount, newCount string) types.HistoryState {
	existing, ok := state.NameMonsterMap[name]
	if !ok {
		return state
	}
	nextMap := cloneMap(state.NameMonsterMap)
	nextMap[name] = types.MonsterHistoryRecord{
		Type:   existing.Type,
		Counts: replaceCount(existing.Counts, oldCount, newCount),
	}
	return types.HistoryState{
		NameMonsterMap: nextMap,
		NameOrder:      state.NameOrder,
		FormDefaults:   state.FormDefaults,
	}
}

// RemoveCount 删除指定名称的某个数量项
func RemoveCount(state types.HistoryState, name, count string) types.HistoryState {
	existing, ok := state.NameMonsterMap[name]
	if !ok {
		return state
	}
	next := make([]string, 0, len(existing.Counts))
	for _, historyCount := range existing.Counts {
		if historyCount != count {
			next = append(next, historyCount)
		}
	}
	nextMap := cloneMap(state.NameMonsterMap)
	nextMap[name] = types.MonsterHistoryRecord{Type: existing.Type, Counts: next}
	return types.HistoryState{
		NameMonsterMap: nextMap,
		NameOrder:      state.NameOrder,
		FormDefaults:   state.FormDefaults,
	}
}

// #endregion

// #region 级联取值解析

// cascadeValue 级联取值内部结果
type cascadeValue struct {
	// value 级联值（无默认值与最近使用值时为空串）
	value string
	// fromDefault 值是否来自显式默认值（false 表示来自最近使用值）
	fromDefault bool
}

// resolveDefaultName 解析指定类型的默认怪物名称（仅显式设置的默认值生效；
// 默认值已悬空（被删除或类型不匹配）时返回空串）
func resolveDefaultName(monsterType types.MonsterType, defaults types.FormDefaults, nameMap types.NameMonsterMap) string {
	customName, ok := defaults.NameByType[monsterType]
	if !ok {
		return ""
	}
	record, exists := nameMap[customName]
	if !exists || record.Type != monsterType {
		return ""
	}
	return customName
}

// resolveDefaultCount 解析指定名称的默认怪物数量（仅显式设置的默认值生效）
func resolveDefaultCount(name string, defaults types.FormDefaults) string {
	return defaults.CountByName[name]
}

// resolveCascadeName 级联解析指定类型的怪物名称：优先默认值，无默认值取该类型最近使用值（键序第一）
func resolveCascadeName(monsterType types.MonsterType, state types.HistoryState) cascadeValue {
	if defaultName := resolveDefaultName(monsterType, state.FormDefaults, state.NameMonsterMap); defaultName != "" {
		return cascadeValue{value: defaultName, fromDefault: true}
	}
	for _, name := range state.NameOrder {
		if record, ok := state.NameMonsterMap[name]; ok && record.Type == monsterType {
			return cascadeValue{value: name}
		}
	}
	return cascadeValue{}
}

// resolveCascadeCount 级联解析指定名称的怪物数量：优先默认值，无默认值取数量历史首位（最近使用）
func resolveCascadeCount(name string, state types.HistoryState) cascadeValue {
	if defaultCount := resolveDefaultCount(name, state.FormDefaults); defaultCount != "" {
		return cascadeValue{value: defaultCount, fromDefault: true}
	}
	record, ok := state.NameMonsterMap[name]
	if !ok || len(record.Counts) == 0 {
		return cascadeValue{}
	}
	return cascadeValue{value: record.Counts[0]}
}

// pickCascadePrefix 按取值来源选择 toast 前缀
func pickCascadePrefix(result cascadeValue, defaultPrefix, recentPrefix string) string {
	if result.fromDefault {
		return defaultPrefix
	}
	return recentPrefix
}

// buildCascadePart 生成单个级联取值项的 toast 片段（无数值时返回空串）
func buildCascadePart(result cascadeValue, defaultPrefix, recentPrefix string) string {
	if result.value == "" {
		return ""
	}
	return pickCascadePrefix(result, defaultPrefix, recentPrefix) + result.value
}

// CascadeOnTypeChange 切换怪物类型后的级联：名称切换到该类型级联值，数量级联到该名称级联值。
// 返回名称、数量与 toast 文案（均无数值时 toast 为空串）。
func CascadeOnTypeChange(state types.HistoryState, monsterType types.MonsterType) types.CascadeResult {
	nameResult := resolveCascadeName(monsterType, state)
	countResult := resolveCascadeCount(nameResult.value, state)
	namePart := buildCascadePart(nameResult, cascadeNameDefaultPrefix, cascadeNameRecentPrefix)
	countPart := buildCascadePart(countResult, cascadeCountDefaultPrefix, cascadeCountRecentPrefix)
	toastText := namePart
	if toastText == "" {
		toastText = countPart
	} else if countPart != "" {
		toastText += cascadeToastJoiner + countPart
	}
	return types.CascadeResult{
		Name:      nameResult.value,
		Count:     countResult.value,
		Type:      monsterType,
		ToastText: toastText,
	}
}

// CascadeOnNameSelect 选中历史名称后的级联：回填绑定类型，数量级联到该名称级联值。
// 名称无绑定记录时返回的 Type 为空串，前端据此判断是否应用回填。
func CascadeOnNameSelect(state types.HistoryState, name string) types.CascadeResult {
	record, ok := state.NameMonsterMap[name]
	if !ok {
		return types.CascadeResult{Name: name}
	}
	countResult := resolveCascadeCount(name, state)
	toastText := ""
	if countResult.value != "" {
		toastText = pickCascadePrefix(countResult, cascadeCountDefaultPrefix, cascadeCountRecentPrefix) + countResult.value
	}
	return types.CascadeResult{
		Name:      name,
		Count:     countResult.value,
		Type:      record.Type,
		ToastText: toastText,
	}
}

// #endregion
