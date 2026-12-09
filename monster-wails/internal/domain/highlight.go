package domain

import (
	"time"

	"monster-wails/internal/types"
)

// #region 日界与游戏日期

// highlightDayStart 将时间对齐到所属高亮判定日的起点：
// 以凌晨 DayBoundaryHour 点作为一天分割线，回拨分界小时后取当天 0 点，
// 使 0 点至分界点前的时间归属于前一天
func highlightDayStart(moment time.Time) time.Time {
	shifted := moment.Add(-types.DayBoundaryHour * time.Hour)
	year, month, day := shifted.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, shifted.Location())
}

// GameDateString 以凌晨 4 点为基准的游戏日期字符串（YYYY-MM-DD）
func GameDateString(now time.Time) string {
	return now.Add(-types.DayBoundaryHour * time.Hour).Format("2006-01-02")
}

// #endregion

// #region 高亮判定

// isIntervalWindowHighlighted 判断「每隔 1 天」日期窗口是否命中：
// 从锚点偏移起始日起，每隔 HighlightIntervalDays 天高亮一次
func isIntervalWindowHighlighted(anchor time.Time, windowStartOffset int, nowDay time.Time) bool {
	anchorDay := highlightDayStart(anchor)
	// 两个判定日起点均为本地 0 点，按小时差折算天数，避免夏令时干扰
	dayDiff := int(nowDay.Sub(anchorDay).Hours() / 24)
	if dayDiff < windowStartOffset {
		return false
	}
	return (dayDiff-windowStartOffset)%types.HighlightIntervalDays == 0
}

// IsExtraInfoHighlighted 判断账号卡片的额外信息当前是否应高亮。
// anchorTime 为毫秒时间戳（最近一次保存时间），0 表示无锚点（历史数据兜底不高亮）；
// now 为当前时间，测试时可注入固定值。
func IsExtraInfoHighlighted(rule types.HighlightRule, weekdays []int, anchorTime int64, now time.Time) bool {
	if rule == types.HighlightRuleNone {
		return false
	}
	nowDay := highlightDayStart(now)
	// 每周指定星期：不依赖锚点，当前判定日的星期命中所选集合即高亮
	if rule == types.HighlightRuleWeekday {
		for _, weekday := range weekdays {
			if int(nowDay.Weekday()) == weekday {
				return true
			}
		}
		return false
	}
	// 当天/次日起规则：历史数据无锚点时无法计算窗口，兜底不高亮
	if anchorTime == 0 {
		return false
	}
	anchor := time.UnixMilli(anchorTime)
	if rule == types.HighlightRuleTomorrow {
		return isIntervalWindowHighlighted(anchor, 1, nowDay)
	}
	return isIntervalWindowHighlighted(anchor, 0, nowDay)
}

// #endregion
