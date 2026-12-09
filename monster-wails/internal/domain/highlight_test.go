package domain

import (
	"testing"
	"time"

	"monster-wails/internal/types"
)

// #region 测试时间构造

const (
	// thursday 周四（与 dayjs day() 一致：0=周日 … 6=周六）
	thursday = 4
	// friday 周五
	friday = 5
	// sunday 周日
	sunday = 0
)

// atTime 构造本地时间（YYYY-MM-DD HH:mm）
func atTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation("2006-01-02 15:04", value, time.Local)
	if err != nil {
		t.Fatalf("测试时间构造失败: %v", err)
	}
	return parsed
}

// #endregion

// #region 日期窗口规则测试（与 src/utils/highlightRule.test.ts 对齐）

func TestIsExtraInfoHighlighted_DateWindow(t *testing.T) {
	// 锚点时间：2026-12-03（周四）15:30 本地时间
	anchor := atTime(t, "2026-12-03 15:30").UnixMilli()
	// 凌晨锚点：2026-12-03 02:00（凌晨 4 点分界前，归属于 12-02 判定日）
	earlyAnchor := atTime(t, "2026-12-03 02:00").UnixMilli()

	cases := []struct {
		// name 用例名
		name string
		// rule 高亮规则
		rule types.HighlightRule
		// anchorTime 锚点时间戳
		anchorTime int64
		// now 当前时间
		now time.Time
		// want 期望是否高亮
		want bool
	}{
		{name: "未配置规则不高亮", rule: types.HighlightRuleNone, anchorTime: anchor, now: atTime(t, "2026-12-03 12:00"), want: false},
		{name: "当天起-锚点当天高亮", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-03 12:00"), want: true},
		{name: "当天起-隔一天高亮", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-05 12:00"), want: true},
		{name: "当天起-隔三天高亮", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-07 12:00"), want: true},
		{name: "当天起-锚点前不高亮", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-02 12:00"), want: false},
		{name: "当天起-间隔外不高亮1", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-04 12:00"), want: false},
		{name: "当天起-间隔外不高亮2", rule: types.HighlightRuleToday, anchorTime: anchor, now: atTime(t, "2026-12-06 12:00"), want: false},
		{name: "次日起-次日高亮", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-04 12:00"), want: true},
		{name: "次日起-隔两天高亮", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-06 12:00"), want: true},
		{name: "次日起-隔四天高亮", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-08 12:00"), want: true},
		{name: "次日起-锚点当天不高亮", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-03 12:00"), want: false},
		{name: "次日起-间隔外不高亮1", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-05 12:00"), want: false},
		{name: "次日起-间隔外不高亮2", rule: types.HighlightRuleTomorrow, anchorTime: anchor, now: atTime(t, "2026-12-09 12:00"), want: false},
		{name: "无锚点-当天起不高亮", rule: types.HighlightRuleToday, anchorTime: 0, now: atTime(t, "2026-12-03 12:00"), want: false},
		{name: "无锚点-次日起不高亮", rule: types.HighlightRuleTomorrow, anchorTime: 0, now: atTime(t, "2026-12-04 12:00"), want: false},
		// 凌晨 4 点日界：锚点在 4 点前归属 12-02 判定日
		{name: "日界-当天03:59仍属锚点判定日", rule: types.HighlightRuleToday, anchorTime: earlyAnchor, now: atTime(t, "2026-12-03 03:59"), want: true},
		{name: "日界-当天04:00进入次日判定日", rule: types.HighlightRuleToday, anchorTime: earlyAnchor, now: atTime(t, "2026-12-03 04:00"), want: false},
		{name: "日界-次日03:59仍属间隔外", rule: types.HighlightRuleToday, anchorTime: earlyAnchor, now: atTime(t, "2026-12-04 03:59"), want: false},
		{name: "日界-次日04:00相差2天高亮", rule: types.HighlightRuleToday, anchorTime: earlyAnchor, now: atTime(t, "2026-12-04 04:00"), want: true},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := IsExtraInfoHighlighted(item.rule, nil, item.anchorTime, item.now); got != item.want {
				t.Errorf("IsExtraInfoHighlighted() = %v，期望 %v", got, item.want)
			}
		})
	}
}

// #endregion

// #region 每周星期规则测试

func TestIsExtraInfoHighlighted_Weekday(t *testing.T) {
	anchor := atTime(t, "2026-12-03 15:30").UnixMilli()
	cases := []struct {
		// name 用例名
		name string
		// weekdays 选中的星期
		weekdays []int
		// now 当前时间
		now time.Time
		// want 期望是否高亮
		want bool
	}{
		{name: "周四命中", weekdays: []int{thursday}, now: atTime(t, "2026-12-03 12:00"), want: true},
		{name: "下周四仍命中", weekdays: []int{thursday}, now: atTime(t, "2026-12-10 12:00"), want: true},
		{name: "周五不命中", weekdays: []int{thursday}, now: atTime(t, "2026-12-04 12:00"), want: false},
		{name: "多选周五命中", weekdays: []int{thursday, friday}, now: atTime(t, "2026-12-04 12:00"), want: true},
		{name: "多选周六不命中", weekdays: []int{thursday, friday}, now: atTime(t, "2026-12-05 12:00"), want: false},
		{name: "空星期集合不高亮", weekdays: []int{}, now: atTime(t, "2026-12-03 12:00"), want: false},
		{name: "未选星期不高亮", weekdays: nil, now: atTime(t, "2026-12-03 12:00"), want: false},
		// 2026-12-07 为周一：03:59 仍属周日判定日，04:00 起进入周一判定日
		{name: "日界-周一03:59命中周日", weekdays: []int{sunday}, now: atTime(t, "2026-12-07 03:59"), want: true},
		{name: "日界-周一04:00不再命中周日", weekdays: []int{sunday}, now: atTime(t, "2026-12-07 04:00"), want: false},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := IsExtraInfoHighlighted(types.HighlightRuleWeekday, item.weekdays, anchor, item.now); got != item.want {
				t.Errorf("IsExtraInfoHighlighted() = %v，期望 %v", got, item.want)
			}
		})
	}
}

// #endregion
