package storage

import (
	_ "embed"
	"encoding/json"

	"monster-wails/internal/domain"
	"monster-wails/internal/types"
)

// #region 系统内置初始历史（名称与数量选项）

//go:embed default_history.json
var defaultHistoryJSON []byte

// emptyHistoryState 返回空历史状态（所有切片与映射均初始化为非 nil，避免 JSON 序列化为 null 导致前端崩溃）
func emptyHistoryState() types.HistoryState {
	return types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{},
		NameOrder:      []string{},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{},
			NameByType:  map[types.MonsterType]string{},
		},
		DishItems:    []types.DishItem{},
		DishRowTitle: domain.DefaultDishRowTitle,
	}
}

// loadDefaultHistory 解析内置初始历史并归一化空切片/映射；解析失败时回退空历史
func loadDefaultHistory() types.HistoryState {
	var state types.HistoryState
	if err := json.Unmarshal(defaultHistoryJSON, &state); err != nil || state.NameMonsterMap == nil {
		return emptyHistoryState()
	}
	state.DishRowTitle = domain.DefaultDishRowTitle
	// 内置 JSON 未包含 dishItems 等字段时反序列化为 nil，经 MergeHistoryState 统一初始化为空切片/空映射
	return domain.MergeHistoryState(emptyHistoryState(), state)
}

// mergeDefaultHistory 将系统内置初始历史合并到用户历史中（用户已有配置优先）
func mergeDefaultHistory(user types.HistoryState) types.HistoryState {
	return domain.MergeHistoryState(user, loadDefaultHistory())
}

// #endregion
