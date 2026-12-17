import { describe, expect, it } from "vitest";
import { formatElapsedClock, formatElapsedTime } from "./calc";

// #region 时间格式化测试

const
  NEGATIVE_ELAPSED_MS = -1,
  VALID_ELAPSED_MS = 3661001;

describe("时间格式化", () => {
  it("负毫秒兜底为零，不渲染负数时分秒", () => {
    expect(formatElapsedTime(NEGATIVE_ELAPSED_MS)).toBe("00:00:00:000");
    expect(formatElapsedClock(NEGATIVE_ELAPSED_MS)).toBe("00:00:00");
  });

  it("正常毫秒按时分秒与毫秒格式化", () => {
    expect(formatElapsedTime(VALID_ELAPSED_MS)).toBe("01:01:01:001");
    expect(formatElapsedClock(VALID_ELAPSED_MS)).toBe("01:01:01");
  });
});

// #endregion
