import { describe, expect, it } from "vitest";
import { WHEEL_COOLDOWN_MS, computeNextWheelValue, shouldTriggerCycle } from "./wheelCycle";

// #region 滚轮循环切换与节流纯函数测试

const
  ITEMS = ["小怪", "精英怪"],
  WHEEL_DOWN = 100,
  WHEEL_UP = -100,
  ZERO_DELTA = 0,
  BASE_TIME = 10000,
  TINY_DELTA = 1,
  HALF_DIVISOR = 2,
  HALF_COOLDOWN = Math.floor(WHEEL_COOLDOWN_MS / HALF_DIVISOR);

describe("computeNextWheelValue", () => {
  it("向下滚切换下一项并在末尾循环回首项", () => {
    expect(computeNextWheelValue(ITEMS, "小怪", WHEEL_DOWN)).toBe("精英怪");
    expect(computeNextWheelValue(ITEMS, "精英怪", WHEEL_DOWN)).toBe("小怪");
  });

  it("向上滚切换上一项并在首项循环回末项", () => {
    expect(computeNextWheelValue(ITEMS, "精英怪", WHEEL_UP)).toBe("小怪");
    expect(computeNextWheelValue(ITEMS, "小怪", WHEEL_UP)).toBe("精英怪");
  });

  it("当前值不在列表中时按方向取首末项，空列表或零增量不切换", () => {
    expect(computeNextWheelValue(ITEMS, "自定义", WHEEL_DOWN)).toBe("小怪");
    expect(computeNextWheelValue(ITEMS, "自定义", WHEEL_UP)).toBe("精英怪");
    expect(computeNextWheelValue([], "自定义", WHEEL_DOWN)).toBeNull();
    expect(computeNextWheelValue(ITEMS, "小怪", ZERO_DELTA)).toBeNull();
  });
});

describe("shouldTriggerCycle", () => {
  it("首次滚动允许触发，冷却期内拦截，超过冷却期后允许再次触发", () => {
    expect(shouldTriggerCycle(WHEEL_DOWN, BASE_TIME, ZERO_DELTA)).toBe(true);
    expect(shouldTriggerCycle(WHEEL_DOWN, BASE_TIME + HALF_COOLDOWN, BASE_TIME)).toBe(false);
    expect(shouldTriggerCycle(WHEEL_DOWN, BASE_TIME + WHEEL_COOLDOWN_MS, BASE_TIME)).toBe(true);
  });

  it("过滤绝对值小于最小增量的触控板噪声", () => {
    expect(shouldTriggerCycle(TINY_DELTA, BASE_TIME, ZERO_DELTA)).toBe(false);
    expect(shouldTriggerCycle(-TINY_DELTA, BASE_TIME, ZERO_DELTA)).toBe(false);
  });
});

// #endregion
