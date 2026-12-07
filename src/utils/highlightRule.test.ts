import dayjs from "dayjs";
import { describe, expect, it } from "vitest";
import {
  HIGHLIGHT_RULE_TODAY,
  HIGHLIGHT_RULE_TOMORROW,
  HIGHLIGHT_RULE_WEEKDAY,
} from "../configs";
import { isExtraInfoHighlighted } from "./highlightRule";

// #region 测试常量
const
  /** 锚点时间：2026-12-03（周四）15:30 本地时间 */
  ANCHOR_TIME = dayjs("2026-12-03 15:30").valueOf(),
  /** 凌晨锚点时间：2026-12-03 02:00 本地时间（凌晨 4 点分界前，归属于 12-02 判定日） */
  EARLY_ANCHOR_TIME = dayjs("2026-12-03 02:00").valueOf(),
  /** 周四（dayjs 的 day() 值） */
  THURSDAY = 4,
  /** 周五（dayjs 的 day() 值） */
  FRIDAY = 5,
  /** 周日（dayjs 的 day() 值） */
  SUNDAY = 0,
  /**
   * 构造指定日期中午 12:00 的时间戳
   * @param dateText 日期文本（YYYY-MM-DD）
   * @returns 时间戳
   */
  atNoon = (dateText: string): number => dayjs(`${dateText} 12:00`).valueOf(),
  /**
   * 构造指定日期时间的时间戳
   * @param dateTimeText 日期时间文本（YYYY-MM-DD HH:mm）
   * @returns 时间戳
   */
  atTime = (dateTimeText: string): number => dayjs(dateTimeText).valueOf();
// #endregion

// #region 测试用例
describe("isExtraInfoHighlighted date window rules", () => {
  it("returns false when rule is not configured", () => {
    expect(isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, now: atNoon("2026-12-03") })).toBe(false);
  });

  it("highlights every other day from anchor day for today rule", () => {
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-03") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-05") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-07") })
    ).toBe(true);
  });

  it("does not highlight off-interval days or days before anchor for today rule", () => {
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-02") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-04") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-06") })
    ).toBe(false);
  });

  it("highlights every other day from the day after anchor for tomorrow rule", () => {
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-04") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-06") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-08") })
    ).toBe(true);
  });

  it("does not highlight anchor day or off-interval days for tomorrow rule", () => {
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-03") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-05") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-09") })
    ).toBe(false);
  });

  it("returns false when anchor time is missing for date window rules", () => {
    expect(isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_TODAY, now: atNoon("2026-12-03") })).toBe(false);
    expect(isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_TOMORROW, now: atNoon("2026-12-04") })).toBe(false);
  });

  it("treats 4 AM as the day boundary for date window rules", () => {
    // 锚点在凌晨 4 点前，归属于 12-02 判定日；当天 03:59 仍属同一判定日 → 高亮
    expect(
      isExtraInfoHighlighted({ anchorTime: EARLY_ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atTime("2026-12-03 03:59") })
    ).toBe(true);
    // 当天 04:00 起进入 12-03 判定日，与锚点判定日相差 1 天 → 不在间隔上
    expect(
      isExtraInfoHighlighted({ anchorTime: EARLY_ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atTime("2026-12-03 04:00") })
    ).toBe(false);
    // 12-04 03:59 仍属 12-03 判定日 → 不高亮；12-04 04:00 进入 12-04 判定日，相差 2 天 → 高亮
    expect(
      isExtraInfoHighlighted({ anchorTime: EARLY_ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atTime("2026-12-04 03:59") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: EARLY_ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_TODAY, now: atTime("2026-12-04 04:00") })
    ).toBe(true);
  });
});

describe("isExtraInfoHighlighted weekday rule", () => {
  it("highlights on matched weekdays every week for weekday rule", () => {
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [THURSDAY], now: atNoon("2026-12-03") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [THURSDAY], now: atNoon("2026-12-10") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [THURSDAY], now: atNoon("2026-12-04") })
    ).toBe(false);
  });

  it("supports multiple selected weekdays", () => {
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [THURSDAY, FRIDAY], now: atNoon("2026-12-04") })
    ).toBe(true);
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [THURSDAY, FRIDAY], now: atNoon("2026-12-05") })
    ).toBe(false);
  });

  it("returns false when weekday rule has no selected weekdays", () => {
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [], now: atNoon("2026-12-03") })
    ).toBe(false);
    expect(
      isExtraInfoHighlighted({ anchorTime: ANCHOR_TIME, highlightRule: HIGHLIGHT_RULE_WEEKDAY, now: atNoon("2026-12-03") })
    ).toBe(false);
  });

  it("treats 4 AM as the day boundary for weekday rule", () => {
    // 2026-12-07 为周一，凌晨 03:59 仍属周日判定日 → 命中周日高亮
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [SUNDAY], now: atTime("2026-12-07 03:59") })
    ).toBe(true);
    // 04:00 起进入周一判定日 → 不再命中周日
    expect(
      isExtraInfoHighlighted({ highlightRule: HIGHLIGHT_RULE_WEEKDAY, highlightWeekdays: [SUNDAY], now: atTime("2026-12-07 04:00") })
    ).toBe(false);
  });
});
// #endregion
