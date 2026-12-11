import { ZERO } from "../configs";

// #region 类型定义

/** 滚轮事件处理决策 */
export interface WheelAction {
  /** 是否拦截页面默认滚动 */
  blocked: boolean;
  /** 实际切换目标值（null 表示仅拦截不切换） */
  nextValue: string | null;
}

/** 滚轮事件上下文 */
export interface WheelContext {
  /** 选项列表 */
  items: string[];
  /** 当前选中值 */
  value: string;
  /** 滚轮纵向增量 */
  deltaY: number;
  /** 当前时间戳（毫秒） */
  nowMs: number;
  /** 上次切换时间戳（毫秒，0 表示未切换过） */
  lastCycleAtMs: number;
}

// #endregion

// #region 滚轮循环切换与节流纯函数

const
  /** 滚轮切换冷却时间（毫秒）：吸收鼠标一格多事件与触控板惯性尾波 */
  WHEEL_COOLDOWN_MS = 180,
  /** 触发切换的最小滚动增量（过滤触控板微小噪声） */
  MIN_WHEEL_DELTA = 4,
  /**
   * 计算滚轮切换后的下一项（循环切换；当前值不在列表中时向下取首项、向上取末项）
   * @param items 选项列表
   * @param currentValue 当前值
   * @param deltaY 滚轮纵向增量（正数向下，负数向上）
   * @returns 下一项值（无需切换时返回 null）
   */
  computeNextWheelValue = (
    items: string[],
    currentValue: string,
    deltaY: number,
  ): string | null => {
    const
      STEP = 1,
      LAST_INDEX = -1,
      currentIndex = items.indexOf(currentValue);
    if (items.length === ZERO || deltaY === ZERO) {
      return null;
    }
    if (currentIndex < ZERO) {
      if (deltaY > ZERO) {
        return items[ZERO];
      }
      return items.at(LAST_INDEX) ?? null;
    }
    return items[(currentIndex + Math.sign(deltaY) * STEP + items.length) % items.length];
  },
  /**
   * 判断是否应实际触发滚轮切换（冷却节流 + 最小增量过滤）
   * @param deltaY 滚轮纵向增量
   * @param nowMs 当前时间戳（毫秒）
   * @param lastCycleAtMs 上次实际切换时间戳（0 表示尚未切换过）
   * @returns 是否允许切换
   */
  shouldTriggerCycle = (
    deltaY: number,
    nowMs: number,
    lastCycleAtMs: number,
  ): boolean => {
    if (Math.abs(deltaY) < MIN_WHEEL_DELTA) {
      return false;
    }
    if (lastCycleAtMs === ZERO) {
      return true;
    }
    return nowMs - lastCycleAtMs >= WHEEL_COOLDOWN_MS;
  },
  /**
   * 计算滚轮事件处理决策：有选项时始终拦截页面滚动，按冷却与增量决定是否切换
   * @param context 滚轮事件上下文
   * @returns 处理决策
   */
  resolveWheelAction = (context: WheelContext): WheelAction => {
    const
      { items, value, deltaY, nowMs, lastCycleAtMs } = context,
      nextValue = computeNextWheelValue(items, value, deltaY);
    if (items.length === ZERO) {
      return { blocked: false, nextValue: null };
    }
    if (nextValue === null || nextValue === value) {
      return { blocked: true, nextValue: null };
    }
    if (!shouldTriggerCycle(deltaY, nowMs, lastCycleAtMs)) {
      return { blocked: true, nextValue: null };
    }
    return { blocked: true, nextValue };
  };

// #endregion

export { computeNextWheelValue, resolveWheelAction, shouldTriggerCycle, WHEEL_COOLDOWN_MS };
