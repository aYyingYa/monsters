import dayjs, { type Dayjs } from "dayjs";
import {
  DAY_BOUNDARY_HOUR,
  HIGHLIGHT_INTERVAL_DAYS,
  HIGHLIGHT_RULE_TOMORROW,
  HIGHLIGHT_RULE_WEEKDAY,
  type HighlightRuleType,
  ZERO,
} from "../configs";

// #region 类型定义
/**
 * 额外信息高亮判定上下文
 */
interface ExtraInfoHighlightContext {
  /**
   * 锚点时间戳（最近一次保存时间，当天/次日起规则必需）
   */
  anchorTime?: number;
  /**
   * 高亮规则类型（未配置则不高亮）
   */
  highlightRule?: HighlightRuleType;
  /**
   * 选中的星期（仅每周指定星期规则生效，值为 dayjs 的 day()：0=周日 … 6=周六）
   */
  highlightWeekdays?: number[];
  /**
   * 当前时间戳（默认取系统时间，测试时可注入固定值）
   */
  now?: number;
}
// #endregion

// #region 常量与判定函数
const
  /** 当天起规则的窗口起始偏移（天）：保存日当天即窗口起点 */
  SAME_DAY_WINDOW_OFFSET = 0,
  /** 次日起规则的窗口起始偏移（天）：保存日次日才进入窗口 */
  NEXT_DAY_WINDOW_OFFSET = 1,
  /**
   * 将时间对齐到所属高亮判定日的起点：以凌晨 DAY_BOUNDARY_HOUR 点作为一天分割线，
   * 回拨分界小时后取当天 0 点，使 0 点至分界点前的时间归属于前一天
   * @param time 时间戳
   * @returns 高亮判定日起点
   */
  getHighlightDayStart = (time: number): Dayjs => dayjs(time).subtract(DAY_BOUNDARY_HOUR, "hour").startOf("day"),
  /**
   * 判断「每隔 1 天」日期窗口是否命中：从锚点偏移起始日起，每隔 HIGHLIGHT_INTERVAL_DAYS 天高亮一次
   * @param anchorTime 锚点时间戳（最近一次保存时间）
   * @param windowStartOffset 窗口起始偏移（天）
   * @param nowDay 当前判定日（已按凌晨分界小时对齐）
   * @returns 是否高亮
   */
  isIntervalWindowHighlighted = (anchorTime: number, windowStartOffset: number, nowDay: Dayjs): boolean => {
    const dayDiff = nowDay.diff(getHighlightDayStart(anchorTime), "day");
    return dayDiff >= windowStartOffset && (dayDiff - windowStartOffset) % HIGHLIGHT_INTERVAL_DAYS === ZERO;
  },
  /**
   * 判断账号卡片的额外信息当前是否应高亮
   * @param context 高亮判定上下文
   * @returns 是否高亮
   */
  isExtraInfoHighlighted = (context: ExtraInfoHighlightContext): boolean => {
    const
      { anchorTime, highlightRule, highlightWeekdays, now = Date.now() } = context,
      nowDay = getHighlightDayStart(now);
    if (!highlightRule) {
      return false;
    }
    // 每周指定星期：不依赖锚点，当前判定日的星期命中所选集合即高亮
    if (highlightRule === HIGHLIGHT_RULE_WEEKDAY) {
      return (highlightWeekdays ?? []).includes(nowDay.day());
    }
    // 当天/次日起规则：历史数据无锚点时无法计算窗口，兜底不高亮
    if (typeof anchorTime !== "number") {
      return false;
    }
    if (highlightRule === HIGHLIGHT_RULE_TOMORROW) {
      return isIntervalWindowHighlighted(anchorTime, NEXT_DAY_WINDOW_OFFSET, nowDay);
    }
    return isIntervalWindowHighlighted(anchorTime, SAME_DAY_WINDOW_OFFSET, nowDay);
  };
// #endregion

export { isExtraInfoHighlighted };
export type { ExtraInfoHighlightContext };
