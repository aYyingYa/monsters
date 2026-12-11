import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import useMonsterStorage from "./useMonsterStorage";
import { DATA_SYNC_INTERVAL } from "../configs";
import {
  ensureDate,
  getGameDate,
  listDates,
  loadMonsters,
} from "../services/wailsBridge";

// #region 桥接替身与测试常量

vi.mock("../services/wailsBridge", () => ({
  ensureDate: vi.fn(),
  getGameDate: vi.fn(),
  listDates: vi.fn(),
  loadMonsters: vi.fn(),
}));

const
  YESTERDAY = "2026-12-11",
  TODAY = "2026-12-12",
  NEXT_DAY = "2026-12-13",
  ASYNC_TIMEOUT_MS = 3000,
  WAIT_OPTIONS = { timeout: ASYNC_TIMEOUT_MS },
  /**
   * 等待锄地存储完成初始化
   * @param result renderHook 返回的响应式引用
   */
  waitStorageReady = async (
    result: { current: ReturnType<typeof useMonsterStorage> }
  ): Promise<void> => {
    await waitFor(() => {
      expect(result.current.activeDate).toBe(TODAY);
    }, WAIT_OPTIONS);
  };

beforeEach(() => {
  vi.resetAllMocks();
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.mocked(getGameDate).mockResolvedValue(TODAY);
  vi.mocked(listDates).mockResolvedValue([YESTERDAY, TODAY]);
  vi.mocked(ensureDate).mockResolvedValue();
  vi.mocked(loadMonsters).mockResolvedValue([]);
});

afterEach(() => {
  vi.useRealTimers();
});

// #endregion

describe("useMonsterStorage 跨天自动翻篇", () => {
  it("跟随今日模式下，凌晨 4 点跨天后自动补建并切换到新游戏日期", async () => {
    const { result } = renderHook(() => useMonsterStorage());
    await waitStorageReady(result);

    vi.mocked(getGameDate).mockResolvedValue(NEXT_DAY);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(DATA_SYNC_INTERVAL);
    });

    await waitFor(() => {
      expect(result.current.activeDate).toBe(NEXT_DAY);
    }, WAIT_OPTIONS);
    expect(ensureDate).toHaveBeenCalledWith(NEXT_DAY);
    expect(result.current.availableDates).toContain(NEXT_DAY);
  });

  it("手动选择历史日期后锁定不自动跳走，重新选回今日后恢复跟随", async () => {
    const { result } = renderHook(() => useMonsterStorage());
    await waitStorageReady(result);

    await act(async () => {
      await result.current.selectDate(YESTERDAY);
    });
    vi.mocked(getGameDate).mockResolvedValue(NEXT_DAY);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(DATA_SYNC_INTERVAL);
    });

    expect(result.current.activeDate).toBe(YESTERDAY);
    expect(result.current.availableDates).toContain(NEXT_DAY);

    await act(async () => {
      await result.current.selectDate(NEXT_DAY);
    });
    expect(result.current.activeDate).toBe(NEXT_DAY);
  });

  it("窗口重新聚焦时立即检查跨天，无需等待同步周期", async () => {
    const { result } = renderHook(() => useMonsterStorage());
    await waitStorageReady(result);

    vi.mocked(getGameDate).mockResolvedValue(NEXT_DAY);
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });

    await waitFor(() => {
      expect(result.current.activeDate).toBe(NEXT_DAY);
    }, WAIT_OPTIONS);
  });
});
