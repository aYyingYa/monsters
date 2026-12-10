import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import FloatingPanel from "./index";
import type { CountCardData, SummaryResult, TimerState } from "../../types/App";
import {
  getFormSnapshot,
  getGameDate,
  getSummary,
  getWindowPosition,
  setWindowPosition,
  timerGetState,
  updateFloatingPosition,
} from "../../services/wailsBridge";

// #region 桥接替身
vi.mock("../../services/wailsBridge", () => ({
  getFormSnapshot: vi.fn(),
  getGameDate: vi.fn(),
  getSummary: vi.fn(),
  getWindowPosition: vi.fn(),
  setWindowPosition: vi.fn(),
  timerGetState: vi.fn(),
  updateFloatingPosition: vi.fn(),
}));
// #endregion

// #region 测试常量与构造
const
  ORIGIN_X = 100,
  ORIGIN_Y = 200,
  MOUSE_DOWN_X = 300,
  MOUSE_DOWN_Y = 400,
  MOUSE_MOVE_X = 350,
  MOUSE_MOVE_Y = 430,
  EXPECTED_X = 150,
  EXPECTED_Y = 230,
  ELITE_COUNT = 3,
  ELITE_LIMIT = 400,
  DEFAULT_COUNT = 12,
  DEFAULT_LIMIT = 2000,
  CALL_COUNT_ONCE = 1,
  COORD_KEY_X = "x",
  COORD_KEY_Y = "y",
  /**
   * 构造单张卡片数据
   * @param count 当前计数
   * @param limit 上限
   * @returns 卡片数据
   */
  buildCard = (count: number, limit: number): CountCardData => ({
    active: false,
    carText: "",
    count,
    inWorldNames: [],
    limit,
    limitWarningText: "",
    notInWorldText: "",
    progressText: `${count}/${limit}`,
    remainingText: "",
    title: "",
  }),
  /**
   * 构造统计摘要
   * @returns 统计摘要
   */
  buildSummary = (): SummaryResult => ({
    default: buildCard(DEFAULT_COUNT, DEFAULT_LIMIT),
    elite: buildCard(ELITE_COUNT, ELITE_LIMIT),
  }),
  /**
   * 渲染浮窗面板
   * @returns 渲染结果
   */
  renderPanel = () => render(
    <AntdApp>
      <FloatingPanel />
    </AntdApp>
  );

// #endregion

describe("FloatingPanel", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(getGameDate).mockResolvedValue("2026-12-10");
    vi.mocked(getSummary).mockResolvedValue(buildSummary());
    vi.mocked(getFormSnapshot).mockResolvedValue({
      count: "27",
      isInCurrentWorld: true,
      name: "浊水",
      type: "精英怪",
    });
    vi.mocked(getWindowPosition).mockResolvedValue({
      [COORD_KEY_X]: ORIGIN_X,
      [COORD_KEY_Y]: ORIGIN_Y,
    });
    vi.mocked(setWindowPosition).mockResolvedValue();
    vi.mocked(updateFloatingPosition).mockResolvedValue();
    const idleState: TimerState = { elapsedMs: 0, mode: "idle", snapshotAt: Date.now() };
    vi.mocked(timerGetState).mockResolvedValue(idleState);
  });

  it("纯文字渲染当前名称与数量、计时及两类累计，本世界为是时名称左侧展示标签，无标题版本与按钮", async () => {
    renderPanel();
    expect(await screen.findByText("浊水 × 27")).toBeInTheDocument();
    expect(screen.getByText("本世界")).toBeInTheDocument();
    expect(screen.getByText("00:00:00")).toBeInTheDocument();
    await waitFor(() => {
      expect(screen.getByText("精英怪 3/400")).toBeInTheDocument();
      expect(screen.getByText("小怪 12/2000")).toBeInTheDocument();
    });
    expect(screen.queryByText(/Monster v/u)).not.toBeInTheDocument();
    expect(screen.queryByRole("button")).not.toBeInTheDocument();
  });

  it("本世界为否时不展示「本世界」标签", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue({
      count: "27",
      isInCurrentWorld: false,
      name: "浊水",
      type: "精英怪",
    });
    renderPanel();
    expect(await screen.findByText("浊水 × 27")).toBeInTheDocument();
    expect(screen.queryByText("本世界")).not.toBeInTheDocument();
  });

  it("表单快照为空时名称与数量展示占位符", async () => {
    vi.mocked(getFormSnapshot).mockResolvedValue(null);
    renderPanel();
    expect(await screen.findByText("-- × --")).toBeInTheDocument();
  });

  it("下一车即将上限时展示预警徽章并携带表单条件查询统计", async () => {
    const warningSummary = buildSummary();
    warningSummary.elite.limitWarningText = "下一车上限";
    vi.mocked(getSummary).mockResolvedValue(warningSummary);
    renderPanel();
    expect(await screen.findByText("下一车上限")).toBeInTheDocument();
    await waitFor(() => {
      expect(getSummary).toHaveBeenCalledWith("2026-12-10", {
        formCount: 27,
        formName: "浊水",
        formType: "精英怪",
      });
    });
  });

  it("已累计触顶时展示已上限徽章", async () => {
    const reachedSummary = buildSummary();
    reachedSummary.elite.limitWarningText = "已上限";
    vi.mocked(getSummary).mockResolvedValue(reachedSummary);
    renderPanel();
    expect(await screen.findByText("已上限")).toBeInTheDocument();
  });

  it("左键拖动时实时移动窗口，松手后持久化最终位置", async () => {
    renderPanel();
    const panel = screen.getByTitle("按住左键拖动浮窗");
    fireEvent.mouseDown(panel, { button: 0, screenX: MOUSE_DOWN_X, screenY: MOUSE_DOWN_Y });
    await waitFor(() => {
      expect(getWindowPosition).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
    fireEvent.mouseMove(window, { screenX: MOUSE_MOVE_X, screenY: MOUSE_MOVE_Y });
    await waitFor(() => {
      expect(setWindowPosition).toHaveBeenCalledWith(EXPECTED_X, EXPECTED_Y);
    });
    fireEvent.mouseUp(window);
    await waitFor(() => {
      expect(updateFloatingPosition).toHaveBeenCalledWith(EXPECTED_X, EXPECTED_Y);
    });
  });

  it("未发生位移的点击不触发位置持久化", async () => {
    renderPanel();
    const panel = screen.getByTitle("按住左键拖动浮窗");
    fireEvent.mouseDown(panel, { button: 0, screenX: MOUSE_DOWN_X, screenY: MOUSE_DOWN_Y });
    await waitFor(() => {
      expect(getWindowPosition).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
    fireEvent.mouseUp(window);
    expect(updateFloatingPosition).not.toHaveBeenCalled();
    expect(await screen.findByText("浊水 × 27")).toBeInTheDocument();
  });
});
