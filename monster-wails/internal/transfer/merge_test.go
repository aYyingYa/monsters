package transfer

import (
	"testing"

	"monster-wails/internal/types"
)

// #region 导入合并测试（以本地已存在为主）

func TestMergeChudi_KeepsLocalDatesAndMergesHistory(t *testing.T) {
	localDates := []string{"2026-12-01"}
	localFiles := map[string][]types.Monster{
		"2026-12-01": {{ID: "local-1", Name: "月铁", Count: 30, Type: types.MonsterTypeElite}},
	}
	localHistory := types.HistoryState{
		NameMonsterMap: types.NameMonsterMap{
			"月铁": {Type: types.MonsterTypeElite, Counts: []string{"30", "26"}},
		},
		NameOrder: []string{"月铁"},
		FormDefaults: types.FormDefaults{
			CountByName: map[string]string{"月铁": "30"},
			NameByType:  map[types.MonsterType]string{types.MonsterTypeElite: "月铁"},
		},
	}
	incoming := types.ChudiTransferData{
		Dates: []string{"2026-12-01", "2026-12-02"},
		Files: map[string][]types.Monster{
			"2026-12-01": {{ID: "remote-1", Name: "浊水", Count: 11, Type: types.MonsterTypeElite}},
			"2026-12-02": {{ID: "remote-2", Name: "弓萨", Count: 26, Type: types.MonsterTypeElite}},
		},
		History: types.HistoryState{
			NameMonsterMap: types.NameMonsterMap{
				"月铁": {Type: types.MonsterTypeElite, Counts: []string{"35", "30"}},
				"浊水": {Type: types.MonsterTypeElite, Counts: []string{"11"}},
			},
			NameOrder: []string{"月铁", "浊水"},
			FormDefaults: types.FormDefaults{
				CountByName: map[string]string{"月铁": "35", "浊水": "11"},
				NameByType:  map[types.MonsterType]string{types.MonsterTypeElite: "浊水"},
			},
		},
	}

	merged := MergeChudi(localDates, localFiles, localHistory, incoming)
	if len(merged.Dates) != 2 || merged.Dates[0] != "2026-12-01" || merged.Dates[1] != "2026-12-02" {
		t.Errorf("合并日期 = %v，期望 [2026-12-01 2026-12-02]", merged.Dates)
	}
	if got := merged.Files["2026-12-01"]; len(got) != 1 || got[0].ID != "local-1" {
		t.Errorf("本地已存在日期应以当前记录为主，得到 %+v", got)
	}
	if got := merged.Files["2026-12-02"]; len(got) != 1 || got[0].ID != "remote-2" {
		t.Errorf("本地缺失日期应补充导入记录，得到 %+v", got)
	}
	if got := merged.History.NameMonsterMap["月铁"].Counts; len(got) != 3 || got[0] != "30" || got[1] != "26" || got[2] != "35" {
		t.Errorf("已存在名称应保留本地数量并合并缺失数量，得到 %v", got)
	}
	if _, ok := merged.History.NameMonsterMap["浊水"]; !ok || merged.History.NameOrder[1] != "浊水" {
		t.Errorf("本地缺失名称应补充，键序 = %v", merged.History.NameOrder)
	}
	if merged.History.FormDefaults.NameByType[types.MonsterTypeElite] != "月铁" || merged.History.FormDefaults.CountByName["浊水"] != "11" {
		t.Errorf("默认值应以本地为主并补齐缺失项，得到 %+v", merged.History.FormDefaults)
	}
}

func TestMergeGuajidi_KeepsLocalAccounts(t *testing.T) {
	local := []types.AccountRecord{{ID: "a-local", UID: "111", AccountName: "本地"}}
	incoming := types.GuajidiTransferData{
		Accounts: []types.AccountRecord{
			{ID: "a-remote-dup", UID: "111", AccountName: "远端重复"},
			{ID: "a-remote-new", UID: "222", AccountName: "远端新增"},
		},
	}
	merged := MergeGuajidi(local, incoming)
	if len(merged.Accounts) != 2 || merged.Accounts[0].ID != "a-local" || merged.Accounts[1].UID != "222" {
		t.Errorf("账号合并应以本地 uid 为主并补充缺失 uid，得到 %+v", merged.Accounts)
	}
}

// #endregion
