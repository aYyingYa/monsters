import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import MonsterCountSummary from "./index";
import type { CountCardData, SummaryResult } from "../../types/App";
import { copyText } from "../../services/wailsBridge";

// #region 桥接替身（复制进度经 Go 侧写剪贴板）
vi.mock("../../services/wailsBridge", () => ({
  copyText: vi.fn(),
}));
// #endregion

// #region 测试常量与构造
const
  mockCopyText = vi.mocked(copyText),
  PC_WIDTH = 1200,
  MOBILE_WIDTH = 375,
  EXPECTED_COLUMNS = 2,
  PROGRESS_TEST_ID = "count-card-progress",
  FIRST_CARD_INDEX = 0,
  ELITE_PROGRESS_TEXT = "0/400",
  REMAINING_TEXT = "还差400只怪上限",
  NOT_IN_WORLD_TEXT = "本世界已无：--",
  CAR_TEXT = "打月铁还需2车",
  /**
   * 构造单张卡片数据（全部文案与 Go 侧 CountCardData 结构一致）
   * @param overrides 覆盖字段
   * @returns 卡片数据
   */
  buildCardData = (overrides: Partial<CountCardData> = {}): CountCardData => ({
    active: false,
    carText: "",
    count: 0,
    inWorldNames: [],
    limit: 400,
    limitWarningText: "",
    notInWorldText: NOT_IN_WORLD_TEXT,
    progressText: ELITE_PROGRESS_TEXT,
    remainingText: REMAINING_TEXT,
    title: "精英怪",
    ...overrides,
  }),
  /**
   * 构造统计摘要
   * @param eliteOverrides 精英怪卡片覆盖字段
   * @returns 统计摘要
   */
  buildSummary = (eliteOverrides: Partial<CountCardData> = {}): SummaryResult => ({
    default: buildCardData({
      limit: 2000,
      progressText: "0/2000",
      remainingText: "还差2000只怪上限",
      title: "小怪",
    }),
    elite: buildCardData(eliteOverrides),
  }),
  /**
   * 设置视口宽度并触发 resize 事件
   * @param width 视口宽度
   */
  setViewportWidth = (width: number): void => {
    window.innerWidth = width;
    window.dispatchEvent(new Event("resize"));
  },
  /**
   * 渲染 MonsterCountSummary 测试组件
   * @param summary 统计摘要
   * @returns 渲染结果
   */
  renderSummary = (summary: SummaryResult | null): ReturnType<typeof render> =>
    render(
      <AntdApp>
        <MonsterCountSummary summary={summary} />
      </AntdApp>,
    );

beforeEach(() => {
  vi.clearAllMocks();
});
// #endregion

// #region 测试用例
describe("MonsterCountSummary", () => {
  it("renders 2 columns on PC", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    const row = screen.getByTestId("count-summary-row"),
      columns = row.querySelectorAll(":scope > .ant-col");
    expect(columns.length).toBe(EXPECTED_COLUMNS);
  });

  it("renders 2 stacked rows on mobile", () => {
    setViewportWidth(MOBILE_WIDTH);
    renderSummary(buildSummary());
    const row = screen.getByTestId("count-summary-row"),
      columns = row.querySelectorAll(":scope > .ant-col");
    expect(columns.length).toBe(EXPECTED_COLUMNS);
  });

  it("renders remaining and not-in-world text on both cards", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    // 两张卡片剩余文案各自独立，「本世界已无」占位文案相同
    expect(screen.getByText(REMAINING_TEXT)).toBeInTheDocument();
    expect(screen.getByText("还差2000只怪上限")).toBeInTheDocument();
    expect(screen.getAllByText(NOT_IN_WORLD_TEXT).length).toBe(EXPECTED_COLUMNS);
  });

  it("hides car text when card is not active", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    expect(screen.queryByText(CAR_TEXT)).not.toBeInTheDocument();
  });

  it("shows car text when card is active", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary({ active: true, carText: CAR_TEXT }));
    expect(screen.getByText(CAR_TEXT)).toBeInTheDocument();
  });

  it("copies progress text on progress click", async () => {
    mockCopyText.mockResolvedValue(true);
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    fireEvent.click(screen.getAllByTestId(PROGRESS_TEST_ID)[FIRST_CARD_INDEX]);
    await waitFor(() => {
      expect(mockCopyText).toHaveBeenCalledWith(ELITE_PROGRESS_TEXT);
    });
  });

  it("renders nothing when summary is null", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(null);
    expect(screen.queryByTestId("count-summary-row")).not.toBeInTheDocument();
  });
});
// #endregion
