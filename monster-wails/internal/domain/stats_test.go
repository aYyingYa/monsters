package domain

import (
	"testing"

	"monster-wails/internal/types"
)

// #region 测试数据构造

// sampleMonsters 样例怪物记录
func sampleMonsters() []types.Monster {
	return []types.Monster{
		{ID: "1", Name: "月铁", Count: 100, Type: types.MonsterTypeElite, IsInCurrentWorld: true},
		{ID: "2", Name: "月铁", Count: 200, Type: types.MonsterTypeElite, IsInCurrentWorld: true},
		{ID: "3", Name: "铁甲", Count: 69, Type: types.MonsterTypeElite, IsInCurrentWorld: false},
		{ID: "4", Name: "小蜘蛛", Count: 500, Type: types.MonsterTypeDefault, IsInCurrentWorld: true},
		{ID: "5", Name: "小蜘蛛", Count: 300, Type: types.MonsterTypeDefault, IsInCurrentWorld: false},
	}
}

// #endregion

// #region 统计摘要测试

func TestBuildSummary_CountsAndNames(t *testing.T) {
	summary := BuildSummary(sampleMonsters(), types.MonsterTypeElite, "", 0)
	if summary.Elite.Count != 369 {
		t.Errorf("精英怪累计 = %d，期望 369", summary.Elite.Count)
	}
	if summary.Default.Count != 800 {
		t.Errorf("小怪累计 = %d，期望 800", summary.Default.Count)
	}
	// 本世界名称去重且保持出现顺序
	if len(summary.Elite.InWorldNames) != 1 || summary.Elite.InWorldNames[0] != "月铁" {
		t.Errorf("精英怪本世界名称 = %v，期望 [月铁]", summary.Elite.InWorldNames)
	}
	if summary.Elite.NotInWorldText != "本世界已无：月铁" {
		t.Errorf("本世界已无文案 = %q", summary.Elite.NotInWorldText)
	}
	// 表单未命中时卡片不激活
	if summary.Elite.Active || summary.Default.Active {
		t.Errorf("表单名称为空时卡片不应激活")
	}
	if summary.Elite.CarText != "" {
		t.Errorf("未激活时车数文案应为空，得到 %q", summary.Elite.CarText)
	}
	if summary.Elite.LimitWarningText != "" {
		t.Errorf("未激活时不应有上限预警，得到 %q", summary.Elite.LimitWarningText)
	}
}

func TestBuildSummary_RemainingAndCarText(t *testing.T) {
	// 精英怪已计 369，上限 400，剩余 31；表单数量 30 → 还需 2 车
	summary := BuildSummary(sampleMonsters(), types.MonsterTypeElite, "月铁", 30)
	elite := summary.Elite
	if !elite.Active {
		t.Errorf("类型匹配且名称数量非空时卡片应激活")
	}
	if elite.RemainingText != "还差31只怪上限" {
		t.Errorf("剩余文案 = %q，期望 还差31只怪上限", elite.RemainingText)
	}
	if elite.CarText != "打月铁还需2车" {
		t.Errorf("车数文案 = %q，期望 打月铁还需2车", elite.CarText)
	}
	if elite.LimitWarningText != "" {
		t.Errorf("剩余 31 > 单车 30 时不应预警，得到 %q", elite.LimitWarningText)
	}
	if elite.ProgressText != "369/400" {
		t.Errorf("进度文本 = %q，期望 369/400", elite.ProgressText)
	}
	// 另一张卡片不受表单影响
	if summary.Default.Active {
		t.Errorf("小怪卡片不应被精英怪表单激活")
	}
}

func TestBuildSummary_NextCarLimitWarning(t *testing.T) {
	for _, total := range []int{370, 372} {
		monsters := []types.Monster{
			{ID: "1", Name: "月铁", Count: total, Type: types.MonsterTypeElite, IsInCurrentWorld: true},
		}
		summary := BuildSummary(monsters, types.MonsterTypeElite, "月铁", 30)
		if summary.Elite.CarText != "打月铁还需1车" {
			t.Errorf("累计 %d 时车数文案 = %q，期望 打月铁还需1车", total, summary.Elite.CarText)
		}
		if summary.Elite.LimitWarningText != "下一车上限" {
			t.Errorf("累计 %d 时预警文案 = %q，期望 下一车上限", total, summary.Elite.LimitWarningText)
		}
		if summary.Default.LimitWarningText != "" {
			t.Errorf("未命中小怪卡片不应有预警，得到 %q", summary.Default.LimitWarningText)
		}
	}
}

func TestBuildSummary_LimitReached(t *testing.T) {
	monsters := []types.Monster{
		{ID: "1", Name: "月铁", Count: 400, Type: types.MonsterTypeElite, IsInCurrentWorld: true},
	}
	summary := BuildSummary(monsters, types.MonsterTypeElite, "月铁", 10)
	if summary.Elite.RemainingText != "已上限" {
		t.Errorf("上限文案 = %q，期望 已上限", summary.Elite.RemainingText)
	}
	if summary.Elite.LimitWarningText != "已上限" {
		t.Errorf("已达上限时预警文案 = %q，期望 已上限", summary.Elite.LimitWarningText)
	}
	// 空记录时名称为空占位
	empty := BuildSummary([]types.Monster{}, "", "", 0)
	if empty.Default.NotInWorldText != "本世界已无：--" {
		t.Errorf("空名称列表文案 = %q，期望 本世界已无：--", empty.Default.NotInWorldText)
	}
	if empty.Default.RemainingText != "还差2000只怪上限" {
		t.Errorf("空记录剩余文案 = %q，期望 还差2000只怪上限", empty.Default.RemainingText)
	}
}

// #endregion
