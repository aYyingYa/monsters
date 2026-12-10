package transfer

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"monster-wails/internal/types"
)

// #region 测试数据工厂

// sampleMonster 合法怪物记录样例
func sampleMonster() types.Monster {
	return types.Monster{
		ID:               "m-1",
		Name:             "骷髅怪",
		Count:            62,
		Type:             types.MonsterTypeElite,
		IsInCurrentWorld: true,
		Time:             1733812800000,
		UsedTime:         1500,
	}
}

// sampleChudiData 合法锄地数据体样例
func sampleChudiData() types.ChudiTransferData {
	return types.ChudiTransferData{
		Dates: []string{"2026-12-01"},
		Files: map[string][]types.Monster{
			"2026-12-01": {sampleMonster()},
		},
		History: types.HistoryState{
			NameMonsterMap: types.NameMonsterMap{
				"骷髅怪": {Type: types.MonsterTypeElite, Counts: []string{"62"}},
			},
			NameOrder: []string{"骷髅怪"},
			FormDefaults: types.FormDefaults{
				CountByName: map[string]string{"骷髅怪": "62"},
				NameByType:  map[types.MonsterType]string{types.MonsterTypeElite: "骷髅怪"},
			},
		},
	}
}

// sampleGuajidiData 合法呱唧地数据体样例
func sampleGuajidiData() types.GuajidiTransferData {
	return types.GuajidiTransferData{
		Accounts: []types.AccountRecord{
			{
				ID:          "a-1",
				UID:         "123456789",
				AccountName: "小号甲",
				Account:     "13800000000",
				Password:    "pwd",
			},
		},
	}
}

// mustMarshalChudi 序列化锄地数据，测试内失败直接终止
func mustMarshalChudi(t *testing.T, data types.ChudiTransferData) []byte {
	t.Helper()
	payload, err := MarshalChudi(data, time.UnixMilli(1733812800000))
	if err != nil {
		t.Fatalf("MarshalChudi() err = %v", err)
	}
	return payload
}

// #endregion

// #region 锄地解析测试

func TestParseChudi(t *testing.T) {
	t.Run("往返保留全部数据", func(t *testing.T) {
		data := sampleChudiData()
		parsed, err := ParseChudi(mustMarshalChudi(t, data))
		if err != nil {
			t.Fatalf("ParseChudi() err = %v", err)
		}
		if len(parsed.Dates) != 1 || parsed.Dates[0] != "2026-12-01" {
			t.Errorf("Dates = %v，期望 [2026-12-01]", parsed.Dates)
		}
		if len(parsed.Files["2026-12-01"]) != 1 || parsed.Files["2026-12-01"][0].Name != "骷髅怪" {
			t.Errorf("Files 解析结果异常: %+v", parsed.Files)
		}
		if len(parsed.History.NameOrder) != 1 || parsed.History.NameOrder[0] != "骷髅怪" {
			t.Errorf("NameOrder = %v，期望 [骷髅怪]", parsed.History.NameOrder)
		}
	})

	t.Run("索引与文件键取并集排序", func(t *testing.T) {
		data := sampleChudiData()
		data.Dates = []string{"2026-12-02", "2026-12-01", "2026-12-01"}
		parsed, err := ParseChudi(mustMarshalChudi(t, data))
		if err != nil {
			t.Fatalf("ParseChudi() err = %v", err)
		}
		if len(parsed.Dates) != 2 || parsed.Dates[0] != "2026-12-01" || parsed.Dates[1] != "2026-12-02" {
			t.Errorf("Dates = %v，期望去重升序 [2026-12-01 2026-12-02]", parsed.Dates)
		}
	})

	t.Run("nameOrder 缺失时按键对齐补齐", func(t *testing.T) {
		data := sampleChudiData()
		data.History.NameOrder = nil
		parsed, err := ParseChudi(mustMarshalChudi(t, data))
		if err != nil {
			t.Fatalf("ParseChudi() err = %v", err)
		}
		if len(parsed.History.NameOrder) != 1 || parsed.History.NameOrder[0] != "骷髅怪" {
			t.Errorf("NameOrder = %v，期望按映射键补齐 [骷髅怪]", parsed.History.NameOrder)
		}
	})

	t.Run("信封校验", func(t *testing.T) {
		cases := []struct {
			name    string
			mutate  func(*types.TransferBundle)
			wantErr string
		}{
			{
				name: "应用标识不符",
				mutate: func(bundle *types.TransferBundle) {
					bundle.App = "other-app"
				},
				wantErr: "不是 Monster 导出文件",
			},
			{
				name: "数据域不匹配",
				mutate: func(bundle *types.TransferBundle) {
					bundle.Kind = types.TransferKindGuajidi
				},
				wantErr: "文件类型不匹配",
			},
			{
				name: "格式版本不受支持",
				mutate: func(bundle *types.TransferBundle) {
					bundle.Version = 2
				},
				wantErr: "文件版本不受支持",
			},
		}
		for _, item := range cases {
			t.Run(item.name, func(t *testing.T) {
				bundle := types.TransferBundle{
					App:        types.TransferAppName,
					Kind:       types.TransferKindChudi,
					Version:    types.TransferFormatVersion,
					ExportedAt: 1733812800000,
				}
				raw, err := json.Marshal(sampleChudiData())
				if err != nil {
					t.Fatalf("数据体序列化失败: %v", err)
				}
				bundle.Data = raw
				item.mutate(&bundle)
				payload, err := json.Marshal(bundle)
				if err != nil {
					t.Fatalf("信封序列化失败: %v", err)
				}
				_, err = ParseChudi(payload)
				if err == nil || !strings.Contains(err.Error(), item.wantErr) {
					t.Errorf("ParseChudi() err = %v，期望包含 %q", err, item.wantErr)
				}
			})
		}
	})

	t.Run("数据体校验", func(t *testing.T) {
		cases := []struct {
			name    string
			mutate  func(*types.ChudiTransferData)
			wantErr string
		}{
			{
				name: "非法日期",
				mutate: func(data *types.ChudiTransferData) {
					data.Dates = []string{"2026-13-01"}
				},
				wantErr: "dates 必须是 YYYY-MM-DD 日期数组",
			},
			{
				name: "怪物名称为空",
				mutate: func(data *types.ChudiTransferData) {
					monsters := data.Files["2026-12-01"]
					monsters[0].Name = " "
					data.Files["2026-12-01"] = monsters
				},
				wantErr: "id 或 name 缺失或为空",
			},
			{
				name: "怪物数量为负",
				mutate: func(data *types.ChudiTransferData) {
					monsters := data.Files["2026-12-01"]
					monsters[0].Count = -1
					data.Files["2026-12-01"] = monsters
				},
				wantErr: "count 必须是非负整数",
			},
			{
				name: "怪物类型非法",
				mutate: func(data *types.ChudiTransferData) {
					monsters := data.Files["2026-12-01"]
					monsters[0].Type = "BOSS"
					data.Files["2026-12-01"] = monsters
				},
				wantErr: "type 取值非法",
			},
			{
				name: "files 键非法日期",
				mutate: func(data *types.ChudiTransferData) {
					data.Files["not-a-date"] = []types.Monster{}
				},
				wantErr: "files 存在非法日期键",
			},
			{
				name: "历史记录类型非法",
				mutate: func(data *types.ChudiTransferData) {
					data.History.NameMonsterMap["骷髅怪"] = types.MonsterHistoryRecord{
						Type:   "BOSS",
						Counts: []string{"62"},
					}
				},
				wantErr: "nameMonsterMap.骷髅怪.type 取值非法",
			},
		}
		for _, item := range cases {
			t.Run(item.name, func(t *testing.T) {
				data := sampleChudiData()
				item.mutate(&data)
				_, err := ParseChudi(mustMarshalChudi(t, data))
				if err == nil || !strings.Contains(err.Error(), item.wantErr) {
					t.Errorf("ParseChudi() err = %v，期望包含 %q", err, item.wantErr)
				}
			})
		}
	})
}

// #endregion

// #region 呱唧地解析测试

func TestParseGuajidi(t *testing.T) {
	t.Run("往返保留全部数据", func(t *testing.T) {
		payload, err := MarshalGuajidi(sampleGuajidiData(), time.UnixMilli(1733812800000))
		if err != nil {
			t.Fatalf("MarshalGuajidi() err = %v", err)
		}
		parsed, err := ParseGuajidi(payload)
		if err != nil {
			t.Fatalf("ParseGuajidi() err = %v", err)
		}
		if len(parsed.Accounts) != 1 || parsed.Accounts[0].UID != "123456789" {
			t.Errorf("Accounts 解析结果异常: %+v", parsed.Accounts)
		}
	})

	t.Run("必填字段校验", func(t *testing.T) {
		cases := []struct {
			name    string
			mutate  func(*types.AccountRecord)
			wantErr string
		}{
			{
				name: "密码为空",
				mutate: func(account *types.AccountRecord) {
					account.Password = ""
				},
				wantErr: "password 缺失或为空",
			},
			{
				name: "高亮规则非法",
				mutate: func(account *types.AccountRecord) {
					account.HighlightRule = "weekly"
				},
				wantErr: "highlightRule 取值非法",
			},
			{
				name: "高亮星期越界",
				mutate: func(account *types.AccountRecord) {
					account.HighlightWeekdays = []int{7}
				},
				wantErr: "highlightWeekdays 必须是 0-6 的整数数组",
			},
		}
		for _, item := range cases {
			t.Run(item.name, func(t *testing.T) {
				data := sampleGuajidiData()
				item.mutate(&data.Accounts[0])
				payload, err := MarshalGuajidi(data, time.UnixMilli(1733812800000))
				if err != nil {
					t.Fatalf("MarshalGuajidi() err = %v", err)
				}
				_, err = ParseGuajidi(payload)
				if err == nil || !strings.Contains(err.Error(), item.wantErr) {
					t.Errorf("ParseGuajidi() err = %v，期望包含 %q", err, item.wantErr)
				}
			})
		}
	})
}

// #endregion

// #region 文件名与概况测试

func TestSuggestFileName(t *testing.T) {
	exportedAt := time.Date(2026, 12, 10, 15, 30, 45, 0, time.Local)
	if got := SuggestFileName(types.TransferKindChudi, exportedAt); got != "monster-锄地-20261210-153045.json" {
		t.Errorf("SuggestFileName(chudi) = %q", got)
	}
	if got := SuggestFileName(types.TransferKindGuajidi, exportedAt); got != "monster-呱唧地-20261210-153045.json" {
		t.Errorf("SuggestFileName(guajidi) = %q", got)
	}
}

func TestSummarize(t *testing.T) {
	if got := SummarizeChudi(sampleChudiData()); got != "共 1 个日期文件、1 条怪物记录、1 条名称历史" {
		t.Errorf("SummarizeChudi() = %q", got)
	}
	if got := SummarizeGuajidi(sampleGuajidiData()); got != "共 1 个账号" {
		t.Errorf("SummarizeGuajidi() = %q", got)
	}
}

// #endregion
