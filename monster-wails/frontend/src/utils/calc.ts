import {
  MILLISECONDS_PER_SECOND,
  MINUTES_PER_HOUR,
  SECONDS_PER_MINUTE,
  TIMER_FRACTION_DIGITS,
  TIME_PAD_LENGTH,
  TIME_PAD_STRING,
  TIME_SEPARATOR,
  ZERO,
} from "../configs";

// #region 时间格式化

/**
 * 将毫秒时长格式化为 时:分:秒:毫秒（负毫秒兜底为零）
 * @param elapsedMs 毫秒时长
 * @returns 格式化后的时间字符串
 */
export const formatElapsedTime = (elapsedMs: number): string => {
    const safeElapsedMs = Math.max(ZERO, elapsedMs),
     fractional = safeElapsedMs % MILLISECONDS_PER_SECOND,
     parts = [
      Math.floor(safeElapsedMs / MILLISECONDS_PER_SECOND / SECONDS_PER_MINUTE / MINUTES_PER_HOUR),
      Math.floor((safeElapsedMs / MILLISECONDS_PER_SECOND / SECONDS_PER_MINUTE) % MINUTES_PER_HOUR),
      Math.floor((safeElapsedMs / MILLISECONDS_PER_SECOND) % SECONDS_PER_MINUTE),
    ].map((value) => value.toString().padStart(TIME_PAD_LENGTH, TIME_PAD_STRING));

    return [...parts, fractional.toString().padStart(TIMER_FRACTION_DIGITS, TIME_PAD_STRING)]
      .join(TIME_SEPARATOR);
  },
  /**
   * 将毫秒时长格式化为 时:分:秒（浮窗等紧凑场景使用，避免日期时区偏移；负毫秒兜底为零）
   * @param elapsedMs 毫秒时长
   * @returns 格式化后的时分秒字符串
   */
  formatElapsedClock = (elapsedMs: number): string => {
    const safeElapsedMs = Math.max(ZERO, elapsedMs),
     parts = [
      Math.floor(safeElapsedMs / MILLISECONDS_PER_SECOND / SECONDS_PER_MINUTE / MINUTES_PER_HOUR),
      Math.floor((safeElapsedMs / MILLISECONDS_PER_SECOND / SECONDS_PER_MINUTE) % MINUTES_PER_HOUR),
      Math.floor((safeElapsedMs / MILLISECONDS_PER_SECOND) % SECONDS_PER_MINUTE),
    ].map((value) => value.toString().padStart(TIME_PAD_LENGTH, TIME_PAD_STRING));

    return parts.join(TIME_SEPARATOR);
  };
// #endregion
