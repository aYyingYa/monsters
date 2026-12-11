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

// emptyHistoryState 返回空历史状态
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

// loadDefaultHistory 解析内置初始历史；解析失败时回退空历史
func loadDefaultHistory() types.HistoryState {
	var state types.HistoryState
	if err := json.Unmarshal(defaultHistoryJSON, &state); err != nil || state.NameMonsterMap == nil {
		return emptyHistoryState()
	}
	state.DishRowTitle = domain.DefaultDishRowTitle
	return state
}

// mergeDefaultHistory 将系统内置初始历史合并到用户历史中（用户已有配置优先）
func mergeDefaultHistory(user types.HistoryState) types.HistoryState {
	return domain.MergeHistoryState(user, loadDefaultHistory())
}

// #endregion
