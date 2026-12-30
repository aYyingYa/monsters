import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createElement } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App";
import type { FormValues, HistoryState, SummaryResult } from "./types/App";
import {
  CARD_STUB_FIXTURE,
  EMPTY_HISTORY_FIXTURE,
  IDLE_TIMER_FIXTURE,
  SETTINGS_FIXTURE,
  SUMMARY_STUB_FIXTURE,
} from "./test/appFixtures";
import {
  cascadeOnTypeChange,
  ensureDate,
  getFormSnapshot,
  getGameDate,
  getSettings,
  getSummary,
  getWindowMode,
  listDates,
  loadHistory,
  loadMonsters,
  onCaptureFrameTick,
  onCloseRequested,
  onUpdateAvailable,
  onUpdateProgress,
  onWorldToggled,
  setActiveDate,
  setTimerFormSnapshot,
  timerGetState,
} from "./services/wailsBridge";

// #region 桥接替身与测试数据

vi.mock("./services/wailsBridge", () => ({
  cascadeOnTypeChange: vi.fn(),
  ensureDate: vi.fn(),
  getFormSnapshot: vi.fn(),
  getGameDate: vi.fn(),
  getSettings: vi.fn(),
  getSummary: vi.fn(),
  getWindowMode: vi.fn(),
  listDates: vi.fn(),
  loadHistory: vi.fn(),
  loadMonsters: vi.fn(),
  onCaptureFrameTick: vi.fn(),
  onCloseRequested: vi.fn(),
  onUpdateAvailable: vi.fn(),
  onUpdateProgress: vi.fn(),
  onWorldToggled: vi.fn(),
  pushCaptureFrame: vi.fn(),
  setActiveDate: vi.fn(),
  setTimerFormSnapshot: vi.fn(),
  timerGetState: vi.fn(),
}));

const
  CALL_COUNT_ONCE = 1,
  SUMMARY_CARD_COUNT = 2,
  ASYNC_TIMEOUT_MS = 3000,
  WAIT_OPTIONS = { timeout: ASYNC_TIMEOUT_MS },
  RUNNING_ELAPSED_MS = 1200,
  SNAPSHOT: FormValues = {
    count: "26",
    isInCurrentWorld: true,
    name: "浊水",
    type: "精英怪",
  },
  EDITED_COUNT = "27",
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
  unsubscribe = (): void => {
    // 空取消订阅
  },
  /**
   * 切换 hash 路由并触发 hashchange
   * @param path 目标路径
   */
  switchRoute = (path: string): void => {
    window.location.hash = path;
    fireEvent(window, new Event("hashchange"));
  },
  /**
   * 初始化窗口与事件类桥接 mock
   */
  setupRuntimeMocks = (): void => {
    vi.mocked(getWindowMode).mockResolvedValue({ floating: false, version: "1.3.4" });
    vi.mocked(getSettings).mockResolvedValue(SETTINGS_FIXTURE);
    vi.mocked(onCaptureFrameTick).mockReturnValue(unsubscribe);
    vi.mocked(onCloseRequested).mockReturnValue(unsubscribe);
    vi.mocked(onUpdateAvailable).mockReturnValue(unsubscribe);
    vi.mocked(onUpdateProgress).mockReturnValue(unsubscribe);
    vi.mocked(onWorldToggled).mockReturnValue(unsubscribe);
    vi.mocked(setTimerFormSnapshot).mockResolvedValue();
  },
  /**
   * 初始化锄地数据与计时类桥接 mock
   */
  setupMonsterMocks = (): void => {
    vi.mocked(ensureDate).mockResolvedValue();
    vi.mocked(setActiveDate).mockResolvedValue();
    vi.mocked(loadHistory).mockResolvedValue(EMPTY_HISTORY_FIXTURE);
    vi.mocked(listDates).mockResolvedValue(["2026-12-12"]);
    vi.mocked(getGameDate).mockResolvedValue("2026-12-12");
    vi.mocked(loadMonsters).mockResolvedValue([]);
    vi.mocked(timerGetState).mockResolvedValue(IDLE_TIMER_FIXTURE);
    vi.mocked(getSummary).mockResolvedValue(SUMMARY_STUB_FIXTURE);
  },
  /**
   * 断言名称与数量输入框当前值
   * @param name 期望名称
   * @param count 期望数量
   */
  expectFormValues = (name: string, count: string): void => {
    expect(screen.getByLabelText("怪物名称")).toHaveValue(name);
    expect(screen.getByLabelText("怪物数量")).toHaveValue(count);
  },
  /**
   * 修改数量输入框并等待同步到 Go 侧
   * @param count 新数量
   */
  editCountAndExpectSync = async (count: string): Promise<void> => {
    fireEvent.change(screen.getByLabelText("怪物数量"), { target: { value: count } });
    await waitFor(() => {
      expect(setTimerFormSnapshot).toHaveBeenLastCalledWith({
        count,
        isInCurrentWorld: true,
        name: "浊水",
        type: "精英怪",
      });
    });
  },
  /**
   * 切换到设置页并模拟全局快捷键开始计时
   */
  simulateHotkeyOnSettingsPage = async (): Promise<void> => {
    switchRoute("/settings");
    await screen.findByText("全局快捷键");
    // 模拟在设置页按下全局快捷键开始计时：Go 侧计时状态变化
    vi.mocked(timerGetState).mockResolvedValue({
      elapsedMs: RUNNING_ELAPSED_MS,
      mode: "running",
      snapshotAt: Date.now(),
    });
  },
  /**
   * 断言从未向 Go 推送过空名称快照
   */
  expectNoEmptySnapshotPushed = (): void => {
    const pushedEmpty = vi.mocked(setTimerFormSnapshot).mock.calls.some(
      ([snapshot]) => snapshot?.name === ""
    );
    expect(pushedEmpty).toBe(false);
  };

beforeEach(() => {
  vi.resetAllMocks();
  window.location.hash = "#/home";
  setupRuntimeMocks();
  setupMonsterMocks();
});

// #endregion

describe("App 锄地页保活与快照同步", () => {
  it("初始快照恢复完成前不向 Go 推送空表单快照", async () => {
    const deferred = createDeferred<FormValues>();
    vi.mocked(getFormSnapshot).mockReturnValue(deferred.promise);
    render(createElement(App));

    await waitFor(() => {
      expect(getFormSnapshot).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    }, WAIT_OPTIONS);
    expect(setTimerFormSnapshot).not.toHaveBeenCalled();

    deferred.resolve(SNAPSHOT);
    await waitFor(() => {
      expectFormValues("浊水", "26");
    }, WAIT_OPTIONS);
    expect(cascadeOnTypeChange).not.toHaveBeenCalled();
  });

  it("切到设置页触发快捷键状态变化后再切回，表单值不重置且不重复拉取快照", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
    render(createElement(App));
    await waitFor(() => {
      expectFormValues("浊水", "26");
    }, WAIT_OPTIONS);

    await editCountAndExpectSync(EDITED_COUNT);
    await simulateHotkeyOnSettingsPage();
    switchRoute("/home");

    await waitFor(() => {
      expectFormValues("浊水", EDITED_COUNT);
    });
    expect(getFormSnapshot).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    expect(cascadeOnTypeChange).not.toHaveBeenCalled();
    expectNoEmptySnapshotPushed();
  });

  it("Go 首次启动返回 null 切片（dishItems/nameOrder/inWorldNames）时正常渲染不崩溃", async () => {
    const
      nullSliceHistory = {
        ...EMPTY_HISTORY_FIXTURE,
        dishItems: null,
        nameOrder: null,
      } as unknown as HistoryState,
      nullSliceSummary = {
        default: { ...CARD_STUB_FIXTURE, inWorldNames: null },
        elite: { ...CARD_STUB_FIXTURE, inWorldNames: null },
      } as unknown as SummaryResult;
    vi.mocked(loadHistory).mockResolvedValue(nullSliceHistory);
    vi.mocked(getSummary).mockResolvedValue(nullSliceSummary);
    vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
    render(createElement(App));

    await waitFor(() => {
      expectFormValues("浊水", "26");
    }, WAIT_OPTIONS);
    expect(screen.getAllByText("本世界已无：")).toHaveLength(SUMMARY_CARD_COUNT);
    expect(screen.queryByText("页面渲染出现异常")).not.toBeInTheDocument();
  });

  it("快捷键切换本世界事件同步表单开关并回推快照", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
    render(createElement(App));
    await waitFor(() => {
      expectFormValues("浊水", "26");
    }, WAIT_OPTIONS);
    const
      FIRST_CALL_INDEX = 0,
      FIRST_ARG_INDEX = 0,
      worldSwitch = screen.getByRole("switch", { name: "是否在本世界" }),
      handler = vi.mocked(onWorldToggled).mock.calls[FIRST_CALL_INDEX][FIRST_ARG_INDEX] as (value: boolean) => void;
    expect(worldSwitch).toBeChecked();
    act(() => {
      handler(false);
    });

    await waitFor(() => {
      expect(screen.getByRole("switch", { name: "是否在本世界" })).not.toBeChecked();
    });
    await waitFor(() => {
      expect(setTimerFormSnapshot).toHaveBeenLastCalledWith({
        count: "26",
        isInCurrentWorld: false,
        name: "浊水",
        type: "精英怪",
      });
    });
  });
});
