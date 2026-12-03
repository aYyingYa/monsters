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
  /** 周四（dayjs 的 day() 值） */
  THURSDAY = 4,
  /** 周五（dayjs 的 day() 值） */
  FRIDAY = 5,
  /**
   * 构造指定日期中午 12:00 的时间戳
   * @param dateText 日期文本（YYYY-MM-DD）
   * @returns 时间戳
   */
  atNoon = (dateText: string): number => dayjs(`${dateText} 12:00`).valueOf();
// #endregion

// #region 测试用例
describe("isExtraInfoHighlighted", () => {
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
});
// #endregion
