package domain

import (
	"fmt"
	"strings"

	"monster-wails/internal/types"
)

// #region 统计文案常量

const (
	// limitReachedText 统计卡片已上限文案
	limitReachedText = "已上限"
	// nextCarLimitText 下一车即将达到上限预警文案
	nextCarLimitText = "下一车上限"
	// noCellPrefix 统计卡片无单车数据时前缀文案
	noCellPrefix = "还差"
	// noCellSuffix 统计卡片无单车数据时后缀文案
	noCellSuffix = "只怪上限"
	// notInWorldPrefix 统计卡片「本世界已无」前缀文案
	notInWorldPrefix = "本世界已无："
	// emptyNameListText 空名称列表占位文案
	emptyNameListText = "--"
	// nameListSeparator 名称列表分隔符
	nameListSeparator = "、"
	// progressSeparator 进度文本分隔符（如 62/400）
	progressSeparator = "/"
)

// #endregion

// #region 统计计算

// countByType 按怪物类型累计数量
func countByType(monsters []types.Monster, monsterType types.MonsterType) int {
	total := 0
	for _, monster := range monsters {
		if monster.Type == monsterType {
			total += monster.Count
		}
	}
	return total
}

// inWorldNames 某类型下「在本世界」的怪物名称去重列表（保持出现顺序）
func inWorldNames(monsters []types.Monster, monsterType types.MonsterType) []string {
	seen := make(map[string]struct{})
	names := make([]string, 0)
	for _, monster := range monsters {
		if monster.Type != monsterType || !monster.IsInCurrentWorld {
			continue
		}
		if _, exists := seen[monster.Name]; exists {
			continue
		}
		seen[monster.Name] = struct{}{}
		names = append(names, monster.Name)
	}
	return names
}

// buildRemainingText 剩余数量展示文案
func buildRemainingText(remaining int) string {
	if remaining <= 0 {
		return limitReachedText
	}
	return fmt.Sprintf("%s%d%s", noCellPrefix, remaining, noCellSuffix)
}

// buildCarText 车数预估文案（单车数量为本卡片命中时表单中的数量）
func buildCarText(targetName string, remaining, cell int) string {
	cars := remaining / cell
	if remaining%cell != 0 {
		cars++
	}
	return fmt.Sprintf("打%s还需%d车", targetName, cars)
}

// buildLimitWarningText 上限预警文案：已触顶返回「已上限」，再打一车（当前单车数量）即触顶返回「下一车上限」
func buildLimitWarningText(active bool, remaining, cell int) string {
	if !active {
		return ""
	}
	if remaining <= 0 {
		return limitReachedText
	}
	if remaining <= cell {
		return nextCarLimitText
	}
	return ""
}

// buildNotInWorldText 「本世界已无」完整文案
func buildNotInWorldText(names []string) string {
	if len(names) == 0 {
		return notInWorldPrefix + emptyNameListText
	}
	return notInWorldPrefix + strings.Join(names, nameListSeparator)
}

// buildCountCard 构建单张统计卡片数据
func buildCountCard(
	title string,
	limit int,
	monsters []types.Monster,
	formType types.MonsterType,
	formName string,
	formCount int,
) types.CountCardData {
	count := countByType(monsters, types.MonsterType(title))
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	names := inWorldNames(monsters, types.MonsterType(title))
	// 名称为空（未确定目标）或数量为 0 时卡片不命中，避免无主语文案与 0 文本渲染
	active := formType == types.MonsterType(title) && formName != "" && formCount > 0
	carText := ""
	if active {
		carText = buildCarText(formName, remaining, formCount)
	}
	return types.CountCardData{
		Title:            title,
		Count:            count,
		Limit:            limit,
		ProgressText:     fmt.Sprintf("%d%s%d", count, progressSeparator, limit),
		Active:           active,
		RemainingText:    buildRemainingText(remaining),
		CarText:          carText,
		LimitWarningText: buildLimitWarningText(active, remaining, formCount),
		InWorldNames:     names,
		NotInWorldText:   buildNotInWorldText(names),
	}
}

// BuildSummary 构建统计摘要（精英怪 + 小怪两张卡片，全部文案在 Go 侧算好）
func BuildSummary(monsters []types.Monster, formType types.MonsterType, formName string, formCount int) types.SummaryResult {
	return types.SummaryResult{
		Elite: buildCountCard(
			string(types.MonsterTypeElite), types.EliteMonsterCountLimit,
			monsters, formType, formName, formCount,
		),
		Default: buildCountCard(
			string(types.MonsterTypeDefault), types.DefaultMonsterCountLimit,
			monsters, formType, formName, formCount,
		),
	}
}

// IsLimitReached 判定指定类型的累计数量是否已达上限（达到上限通知用）
func IsLimitReached(monsters []types.Monster, monsterType types.MonsterType) bool {
	limit := types.DefaultMonsterCountLimit
	if monsterType == types.MonsterTypeElite {
		limit = types.EliteMonsterCountLimit
	}
	return countByType(monsters, monsterType) >= limit
}

// #endregion
