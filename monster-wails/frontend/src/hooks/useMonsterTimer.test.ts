import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import useMonsterTimer from "./useMonsterTimer";
import { TIMER_SYNC_INTERVAL, ZERO } from "../configs";
import { timerGetState, timerPause } from "../services/wailsBridge";
import type { TimerState } from "../types/App";

// #region 桥接替身与测试工具

vi.mock("../services/wailsBridge", () => ({
  timerGetState: vi.fn(),
  timerPause: vi.fn(),
  timerReset: vi.fn(),
  timerResume: vi.fn(),
  timerStart: vi.fn(),
}));

const
  BASE_TIME = 100000,
  POLL_ELAPSED_MS = 500,
  PAUSE_ELAPSED_MS = 700,
  STALE_RESUME_TICK_MS = 10,
  /**
   * 创建可手动控制 resolve 时机的 Promise
   * @returns Promise 与 resolve 函数
   */
  createDeferred = <T,>(): {
    promise: Promise<T>;
    resolve: (value: T) => void;
  } => {
    let resolveFn: (value: T) => void = () => {
      // Promise 构造器同步覆盖该占位实现
    };
    const promise = new Promise<T>((resolve) => {
      resolveFn = resolve;
    });
    return {
      promise,
      resolve: (value: T): void => {
        resolveFn(value);
      },
    };
  },
  /**
   * 搭建有状态 Go 计时桥接替身，并支持挂起指定轮询模拟慢 IPC
   * @returns 慢轮询 Promise 与轮询控制对象
   */
  setupRunningTimerBridge = (): {
    pollControl: { captured: boolean; holdNext: boolean };
    slowPoll: ReturnType<typeof createDeferred<TimerState>>;
  } => {
    const
      slowPoll = createDeferred<TimerState>(),
      pollControl = { captured: false, holdNext: false };
    let goState: TimerState = { elapsedMs: ZERO, mode: "running", snapshotAt: BASE_TIME };

    vi.mocked(timerGetState).mockImplementation(() => {
      if (pollControl.holdNext) {
        pollControl.holdNext = false;
        pollControl.captured = true;
        return slowPoll.promise;
      }
      const now = Date.now();
      if (goState.mode !== "running") {
        return Promise.resolve(goState);
      }
      return Promise.resolve({ ...goState, elapsedMs: now - BASE_TIME, snapshotAt: now });
    });
    vi.mocked(timerPause).mockImplementation(() => {
      const now = Date.now();
      goState = { elapsedMs: now - BASE_TIME, mode: "paused", snapshotAt: now };
      return Promise.resolve(goState);
    });
    return { pollControl, slowPoll };
  },
  /**
   * 在 act 中推进假定时器
   * @param ms 推进毫秒数
   */
  advanceTime = async (ms: number): Promise<void> => {
    await act(async () => {
      await vi.advanceTimersByTimeAsync(ms);
    });
  };

// #endregion

describe("useMonsterTimer", () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.useFakeTimers();
    vi.setSystemTime(BASE_TIME);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("暂停后忽略早于暂停发起的慢轮询旧快照，避免插值重启导致秒数回退", async () => {
    const
      { pollControl, slowPoll } = setupRunningTimerBridge(),
      { result } = renderHook(() => useMonsterTimer());
    await advanceTime(ZERO);
    await advanceTime(TIMER_SYNC_INTERVAL);
    pollControl.holdNext = true;
    await advanceTime(PAUSE_ELAPSED_MS - TIMER_SYNC_INTERVAL);
    expect(pollControl.captured && result.current.elapsedMs === PAUSE_ELAPSED_MS).toBe(true);

    // 用户在慢轮询返回前完成暂停
    await act(() => result.current.pauseTimer());
    expect([result.current.mode, result.current.elapsedMs]).toEqual(["paused", PAUSE_ELAPSED_MS]);

    // 旧轮询随后返回 running 快照，不应覆盖 paused 或重启本地插值
    await act(async () => {
      slowPoll.resolve({
        elapsedMs: POLL_ELAPSED_MS,
        mode: "running",
        snapshotAt: BASE_TIME + POLL_ELAPSED_MS,
      });
      await vi.advanceTimersByTimeAsync(STALE_RESUME_TICK_MS);
    });
    expect([result.current.mode, result.current.elapsedMs]).toEqual(["paused", PAUSE_ELAPSED_MS]);
  });
});
