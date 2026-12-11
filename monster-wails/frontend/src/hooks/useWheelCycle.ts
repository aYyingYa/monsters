import { type RefObject, useEffect, useLayoutEffect, useRef } from "react";
import { ZERO } from "../configs";
import { resolveWheelAction } from "../utils/wheelCycle";

// #region 类型定义

/** 滚轮循环切换配置 */
interface UseWheelCycleOptions {
  /** 可切换选项列表 */
  items: string[];
  /** 当前选中值 */
  value: string;
  /** 切换回调 */
  onCycle: (nextValue: string) => void;
  /** 是否禁用滚轮切换 */
  disabled?: boolean;
}

// #endregion

// #region 滚轮循环切换 Hook

const
  /** 空清理函数 */
  noopCleanup = (): void => {
    // 无需清理
  },
  /**
   * 鼠标悬停滚轮循环切换选项（捕获阶段阻止页面滚动；内置冷却节流与最小增量过滤，避免触控板连跳）
   * @param options 切换配置
   * @returns 绑定到输入框外层容器的 ref
   */
  useWheelCycle = <T extends HTMLElement = HTMLDivElement>(
    options: UseWheelCycleOptions,
  ): RefObject<T | null> => {
    const
      containerRef = useRef<T | null>(null),
      latestRef = useRef(options),
      lastCycleAtRef = useRef(ZERO),
      { disabled } = options;

    // 布局阶段同步最新配置，确保 DOM 更新后紧接的滚轮事件读取到最新值
    useLayoutEffect(() => {
      latestRef.current = options;
    }, [options]);

    useEffect(() => {
      const
        element = containerRef.current,
        handleWheel = (event: WheelEvent): void => {
          const
            { items, value, onCycle } = latestRef.current,
            nowMs = Date.now(),
            action = resolveWheelAction({
              deltaY: event.deltaY,
              items,
              lastCycleAtMs: lastCycleAtRef.current,
              nowMs,
              value,
            });
          if (!action.blocked) {
            return;
          }
          event.preventDefault();
          event.stopPropagation();
          if (action.nextValue === null) {
            return;
          }
          lastCycleAtRef.current = nowMs;
          onCycle(action.nextValue);
        };
      if (!element || disabled) {
        return noopCleanup;
      }
      element.addEventListener("wheel", handleWheel, { capture: true, passive: false });
      return (): void => {
        element.removeEventListener("wheel", handleWheel, { capture: true });
      };
    }, [disabled]);

    return containerRef;
  };

// #endregion

export { useWheelCycle };
export type { UseWheelCycleOptions };
