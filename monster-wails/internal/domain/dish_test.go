package domain

import (
	"errors"
	"testing"

	"monster-wails/internal/types"
)

// #region 可点菜配置领域测试

func TestSetDishConfig_ValidationAndPersist(t *testing.T) {
	state := emptyHistoryState()
	state = SaveMonsterHistory(state, eliteName, types.MonsterTypeElite, countFirst)

	saved, err := SetDishConfig(state, " 今日菜单 ", []types.DishItem{
		{Type: types.MonsterTypeElite, Label: " 太子 ", MonsterName: " 雷火太子 "},
		{Type: types.MonsterTypeElite, Label: "月铁", MonsterName: "月铁"},
		{Type: types.MonsterTypeDefault, Label: "史莱姆", MonsterName: "史莱姆"},
	})
	if err != nil {
		t.Fatalf("SetDishConfig 失败: %v", err)
	}
	if len(saved.DishItems) != 3 || saved.DishItems[0].Label != "太子" || saved.DishItems[0].MonsterName != "雷火太子" {
		t.Errorf("可点菜保存结果异常: %+v", saved.DishItems)
	}
	if saved.DishRowTitle != "今日菜单" {
		t.Errorf("可点菜字样应保存为「今日菜单」，得到 %q", saved.DishRowTitle)
	}
	if saved.DishItems[0].ID == "" {
		t.Errorf("新可点菜应自动生成 ID")
	}

	// 保存怪物记录后可点菜配置与字样应保留
	kept := SaveMonsterHistory(saved, normalName, types.MonsterTypeDefault, "100")
	if len(kept.DishItems) != 3 || kept.DishRowTitle != "今日菜单" {
		t.Errorf("保存怪物历史不应丢失可点菜配置或字样，得到 %+v", kept)
	}

	// 怪物改名时，引用旧名的可点菜对应怪物名同步更新，未引用旧名的保持不变
	renamed := UpdateMonsterRecord(saved, eliteName, newEliteName, []string{countSecond})
	if renamed.DishItems[1].MonsterName != newEliteName {
		t.Errorf("改名后可点菜对应怪物名应同步更新，得到 %+v", renamed.DishItems[1])
	}
	if renamed.DishItems[0].MonsterName != "雷火太子" {
		t.Errorf("未引用旧名的可点菜不应受影响，得到 %+v", renamed.DishItems[0])
	}

	// 字样留空时回退默认「可点菜」
	fallback, err := SetDishConfig(saved, "  ", nil)
	if err != nil || fallback.DishRowTitle != DefaultDishRowTitle {
		t.Errorf("空字样应回退默认 %q，得到 (%q, %v)", DefaultDishRowTitle, fallback.DishRowTitle, err)
	}
}

func TestSetDishConfig_RejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name    string
		item    types.DishItem
		wantErr error
	}{
		{name: "展示名为空", item: types.DishItem{Type: types.MonsterTypeElite, Label: " ", MonsterName: "月铁"}, wantErr: ErrDishLabelEmpty},
		{name: "对应怪物名为空", item: types.DishItem{Type: types.MonsterTypeElite, Label: "太子", MonsterName: " "}, wantErr: ErrDishMonsterEmpty},
		{name: "类型非法", item: types.DishItem{Type: "BOSS", Label: "太子", MonsterName: "月铁"}, wantErr: ErrDishTypeInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := SetDishConfig(emptyHistoryState(), DefaultDishRowTitle, []types.DishItem{tc.item}); !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v，期望 %v", err, tc.wantErr)
			}
		})
	}
	// 同类型展示名重复
	dup := []types.DishItem{
		{Type: types.MonsterTypeElite, Label: "太子", MonsterName: "雷火太子"},
		{Type: types.MonsterTypeElite, Label: "太子", MonsterName: "其他"},
	}
	if _, err := SetDishConfig(emptyHistoryState(), DefaultDishRowTitle, dup); !errors.Is(err, ErrDishLabelDuplicated) {
		t.Errorf("重复展示名 err = %v，期望 ErrDishLabelDuplicated", err)
	}
}

func TestMergeHistoryState_MergesDishItems(t *testing.T) {
	base := types.HistoryState{
		DishRowTitle: "本地菜单",
		DishItems:    []types.DishItem{{ID: "1", Type: types.MonsterTypeElite, Label: "太子", MonsterName: "本地名"}},
	}
	incoming := types.HistoryState{
		DishRowTitle: "远端菜单",
		DishItems: []types.DishItem{
			{ID: "2", Type: types.MonsterTypeElite, Label: "太子", MonsterName: "远端名"},
			{Type: types.MonsterTypeElite, Label: "浊水", MonsterName: "浊水"},
		},
	}
	merged := MergeHistoryState(base, incoming)
	if len(merged.DishItems) != 2 || merged.DishItems[0].MonsterName != "本地名" {
		t.Errorf("可点菜合并应以 base 为主并补充缺失项，得到 %+v", merged.DishItems)
	}
	if merged.DishRowTitle != "本地菜单" {
		t.Errorf("可点菜字样应以本地非空值为主，得到 %q", merged.DishRowTitle)
	}
	if merged.DishItems[1].ID == "" {
		t.Errorf("合并补充的可点菜应生成 ID")
	}
	if got := MergeHistoryState(emptyHistoryState(), incoming); got.DishRowTitle != "远端菜单" {
		t.Errorf("本地字样为空时应采用导入字样，得到 %q", got.DishRowTitle)
	}
}

// #endregion
