import { useEffect, useRef, useState } from "react";
import {
  timerGetState,
  timerPause,
  timerReset,
  timerResume,
  timerStart,
} from "../services/wailsBridge";
import { TIMER_SYNC_INTERVAL, TIMER_UPDATE_INTERVAL, ZERO } from "../configs";
import type { TimerMode, TimerState } from "../types/App";

// #region 类型定义
/**
 * 计时器钩子返回结果
 */
interface UseMonsterTimerResult {
  /**
   * 已运行毫秒数（显示用，运行中按快照插值）
   */
  elapsedMs: number;
  /**
   * 当前计时模式
   */
  mode: TimerMode;
  /**
   * 暂停计时（不重置）
   */
  pauseTimer: () => Promise<void>;
  /**
   * 重置计时器为空闲状态
   */
  resetTimer: () => Promise<void>;
  /**
   * 从 Go 侧刷新计时器状态（结束并记录后同步）
   */
  refreshTimerState: () => Promise<void>;
  /**
   * 继续计时
   */
  resumeTimer: () => Promise<void>;
  /**
   * 开始计时
   */
  startTimer: () => Promise<void>;
}
// #endregion

// #region 常量与 Hook 实现
const
  /** 请求序号步长 */
  SEQ_INCREMENT = 1,
  /** 空清理函数：非运行状态无需启动插值定时器 */
  noopCleanup = (): void => {
    // 非运行状态无需清理
  },
  /**
   * 分配下一个异步请求序号
   * @param seqRef 请求序号引用
   * @returns 新请求序号
   */
  allocateRequestSeq = (seqRef: { current: number }): number => {
    const nextSeq = seqRef.current + SEQ_INCREMENT;
    seqRef.current = nextSeq;
    return nextSeq;
  },
  /**
   * 计算显示毫秒数：运行中 = 快照值 + 本地滴答偏移（快照后经过的时间），其余状态直接用快照值（负值兜底为零）
   * @param state 计时器状态快照
   * @param nowMs 本地滴答时刻
   * @returns 显示毫秒数
   */
  resolveDisplayElapsed = (state: TimerState, nowMs: number): number => {
    if (state.mode === "running") {
      return Math.max(ZERO, state.elapsedMs + Math.max(ZERO, nowMs - state.snapshotAt));
    }
    return Math.max(ZERO, state.elapsedMs);
  },
  /**
   * 怪物计时器钩子（状态机在 Go 侧，本 Hook 按快照插值出显示毫秒数）
   * @returns 计时器状态与控制函数
   */
  useMonsterTimer = (): UseMonsterTimerResult => {
    // #region 状态与控制函数
    const
      // 异步请求序号：仅最后发起的请求允许写入状态，避免慢轮询旧快照覆盖暂停/继续等新状态
      latestRequestSeqRef = useRef(ZERO),
      [timerState, setTimerState] = useState<TimerState>({
        elapsedMs: ZERO,
        mode: "idle",
        snapshotAt: ZERO,
      }),
      // 本地滴答时刻：仅在运行中由定时器回调刷新，避免在 effect 体内同步 setState
      [now, setNow] = useState(() => Date.now()),
      /**
       * 执行计时控制动作并丢弃过期响应
       * @param action Go 侧计时控制桥接调用
       */
      runTimerAction = async (action: () => Promise<TimerState>): Promise<void> => {
        const
          requestSeq = allocateRequestSeq(latestRequestSeqRef),
          next = await action();
        if (latestRequestSeqRef.current === requestSeq) {
          setTimerState(next);
        }
      },
      /**
       * 开始计时
       */
      startTimer = async (): Promise<void> => {
        await runTimerAction(timerStart);
      },
      /**
       * 暂停计时
       */
      pauseTimer = async (): Promise<void> => {
        await runTimerAction(timerPause);
      },
      /**
       * 继续计时
       */
      resumeTimer = async (): Promise<void> => {
        await runTimerAction(timerResume);
      },
      /**
       * 重置计时器
       */
      resetTimer = async (): Promise<void> => {
        await runTimerAction(timerReset);
      },
      /**
       * 从 Go 侧刷新计时器状态
       */
      refreshTimerState = async (): Promise<void> => {
        await runTimerAction(timerGetState);
      },
      // 显示毫秒数（运行中按本地滴答插值）
      elapsedMs = resolveDisplayElapsed(timerState, now);
    // #endregion

    // #region 周期拉取 Go 侧计时快照（全局快捷键与界面按钮状态双向同步）
    useEffect(() => {
      let cancelled = false;
      const
        syncFromGo = (): void => {
          const requestSeq = allocateRequestSeq(latestRequestSeqRef);
          timerGetState()
            .then((next) => {
              if (cancelled || latestRequestSeqRef.current !== requestSeq) {
                return;
              }
              setTimerState((prev) => {
                if (
                  prev.mode === next.mode &&
                  prev.elapsedMs === next.elapsedMs &&
                  prev.snapshotAt === next.snapshotAt
                ) {
                  return prev;
                }
                return next;
              });
            })
            .catch((): void => {
              // 拉取失败等待下次同步
            });
        },
        syncId = window.setInterval(syncFromGo, TIMER_SYNC_INTERVAL);
      syncFromGo();
      return (): void => {
        cancelled = true;
        window.clearInterval(syncId);
      };
    }, []);
    // #endregion

    // #region 运行中启动本地插值定时器
    useEffect(() => {
      if (timerState.mode !== "running") {
        return noopCleanup;
      }
      const intervalId = window.setInterval(() => {
        setNow(Date.now());
      }, TIMER_UPDATE_INTERVAL);
      return (): void => {
        window.clearInterval(intervalId);
      };
    }, [timerState.mode]);
    // #endregion

    return {
      elapsedMs,
      mode: timerState.mode,
      pauseTimer,
      refreshTimerState,
      resetTimer,
      resumeTimer,
      startTimer,
    };
  };
// #endregion

export default useMonsterTimer;
export type { TimerMode };
