package domain

import (
	"errors"
	"strings"

	"monster-wails/internal/types"
)

// #region 可点菜配置校验错误

var (
	// ErrDishLabelEmpty 可点菜展示名称为空
	ErrDishLabelEmpty = errors.New("可点菜展示名称不能为空")
	// ErrDishMonsterEmpty 可点菜对应怪物名称为空
	ErrDishMonsterEmpty = errors.New("可点菜对应怪物名称不能为空")
	// ErrDishLabelDuplicated 同类型下可点菜展示名称重复
	ErrDishLabelDuplicated = errors.New("同类型下可点菜展示名称已存在")
	// ErrDishTypeInvalid 可点菜怪物类型非法
	ErrDishTypeInvalid = errors.New("可点菜怪物类型仅支持小怪或精英怪")
)

// #endregion

// #region 可点菜配置保存与合并

const (
	// DefaultDishRowTitle 默认可点菜行前缀字样
	DefaultDishRowTitle = "可点菜"
)

// SetDishConfig 校验并保存可点菜行字样与配置列表（保留原有 ID，新项自动生成 ID；字样为空时回退默认「可点菜」）
func SetDishConfig(state types.HistoryState, rowTitle string, items []types.DishItem) (types.HistoryState, error) {
	normalized := make([]types.DishItem, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		label := strings.TrimSpace(item.Label)
		if label == "" {
			return types.HistoryState{}, ErrDishLabelEmpty
		}
		monsterName := strings.TrimSpace(item.MonsterName)
		if monsterName == "" {
			return types.HistoryState{}, ErrDishMonsterEmpty
		}
		if item.Type != types.MonsterTypeDefault && item.Type != types.MonsterTypeElite {
			return types.HistoryState{}, ErrDishTypeInvalid
		}
		key := string(item.Type) + "\x00" + label
		if _, exists := seen[key]; exists {
			return types.HistoryState{}, ErrDishLabelDuplicated
		}
		seen[key] = struct{}{}
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = MustUUID()
		}
		normalized = append(normalized, types.DishItem{
			ID:          id,
			Type:        item.Type,
			Label:       label,
			MonsterName: monsterName,
		})
	}
	title := strings.TrimSpace(rowTitle)
	if title == "" {
		title = DefaultDishRowTitle
	}
	state.DishItems = normalized
	state.DishRowTitle = title
	return state, nil
}

// resolveDishRowTitle 合并可点菜行字样：本地非空优先，为空时用导入值，均为空回退默认
func resolveDishRowTitle(baseTitle, incomingTitle string) string {
	if strings.TrimSpace(baseTitle) != "" {
		return baseTitle
	}
	if strings.TrimSpace(incomingTitle) != "" {
		return incomingTitle
	}
	return DefaultDishRowTitle
}

// renameDishMonster 怪物名称改名时同步更新可点菜引用的对应怪物名称
func renameDishMonster(items []types.DishItem, oldName, newName string) []types.DishItem {
	if len(items) == 0 {
		return items
	}
	next := make([]types.DishItem, len(items))
	copy(next, items)
	for index, item := range next {
		if item.MonsterName == oldName {
			next[index].MonsterName = newName
		}
	}
	return next
}

// mergeDishItems 合并可点菜配置：以「类型 + 展示名」为唯一键，base 已存在保留，缺失的补充并生成 ID
func mergeDishItems(base, incoming []types.DishItem) []types.DishItem {
	seen := make(map[string]struct{}, len(base)+len(incoming))
	next := make([]types.DishItem, 0, len(base)+len(incoming))
	for _, item := range base {
		seen[string(item.Type)+"\x00"+item.Label] = struct{}{}
		next = append(next, item)
	}
	for _, item := range incoming {
		key := string(item.Type) + "\x00" + item.Label
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		if item.ID == "" {
			item.ID = MustUUID()
		}
		next = append(next, item)
	}
	return next
}

// #endregion
