import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import MonsterCountSummary from "./index";
import type { CountCardData, DishItem, NameMonsterMap, SummaryResult } from "../../types/App";
import { copyText } from "../../services/wailsBridge";

// #region 桥接替身（复制进度与保存可点菜经 Go 侧处理）
vi.mock("../../services/wailsBridge", () => ({
  copyText: vi.fn(),
  saveDishItems: vi.fn(),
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
  SINGLE_COUNT = 1,
  ELITE_PROGRESS_TEXT = "0/400",
  REMAINING_TEXT = "还差400只怪上限",
  NOT_IN_WORLD_PREFIX = "本世界已无：",
  EMPTY_PLACEHOLDER = "--",
  CAR_TEXT = "打月铁还需2车",
  SAMPLE_DISHES: DishItem[] = [
    { id: "d1", label: "太子", monsterName: "雷火太子", type: "精英怪" },
    { id: "d2", label: "史莱姆", monsterName: "史莱姆", type: "小怪" },
  ],
  SAMPLE_MAP: NameMonsterMap = {
    史莱姆: { counts: ["100"], type: "小怪" },
    雷火太子: { counts: ["30"], type: "精英怪" },
  },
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
    notInWorldText: `${NOT_IN_WORLD_PREFIX}${EMPTY_PLACEHOLDER}`,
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
        <MonsterCountSummary
          dishItems={SAMPLE_DISHES}
          dishRowTitle="今日菜单"
          nameMonsterMap={SAMPLE_MAP}
          onSaveDishConfig={() => Promise.resolve()}
          summary={summary}
        />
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

  it("renders remaining text and not-in-world names as tags", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary({ inWorldNames: ["月铁", "弓萨"] }));
    expect(screen.getByText(REMAINING_TEXT)).toBeInTheDocument();
    expect(screen.getByText("还差2000只怪上限")).toBeInTheDocument();
    expect(screen.getAllByText(NOT_IN_WORLD_PREFIX).length).toBe(EXPECTED_COLUMNS);
    expect(screen.getByText("月铁").closest(".ant-tag")).toHaveClass("ant-tag-outlined", "ant-tag-orange");
    expect(screen.getByText("弓萨").closest(".ant-tag")).toHaveClass("ant-tag-outlined", "ant-tag-orange");
    expect(screen.getAllByText(EMPTY_PLACEHOLDER).length).toBe(SINGLE_COUNT);
  });

  it("可点菜行作为截图专属节点按卡片类型过滤，Tag 仅展示名称不带怪物名", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    const screenshotRows = document.querySelectorAll("[data-screenshot-only]");
    expect(screenshotRows.length).toBe(EXPECTED_COLUMNS);
    expect(screenshotRows[FIRST_CARD_INDEX].textContent).toContain("今日菜单：太子");
    expect(screenshotRows[FIRST_CARD_INDEX].textContent).not.toContain("雷火太子");
    expect(screenshotRows[FIRST_CARD_INDEX].textContent).not.toContain("史莱姆");
    expect(screenshotRows[FIRST_CARD_INDEX + SINGLE_COUNT].textContent).toContain("史莱姆");
    expect(screen.getByText("太子").closest(".ant-tag")).toHaveClass("ant-tag-outlined", "ant-tag-cyan");
  });

  it("截图可点菜剔除本世界已无的对应怪物，全部剔除后不渲染该卡片可点菜行", () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary({ inWorldNames: ["雷火太子"] }));
    const screenshotRows = document.querySelectorAll("[data-screenshot-only]");
    expect(screenshotRows.length).toBe(SINGLE_COUNT);
    expect(screenshotRows[FIRST_CARD_INDEX].textContent).toContain("今日菜单：史莱姆");
    expect(screen.queryByText("太子")).not.toBeInTheDocument();
    expect(screen.getByText("雷火太子").closest(".ant-tag")).toHaveClass("ant-tag-outlined", "ant-tag-orange");
    expect(screen.getByText("史莱姆").closest(".ant-tag")).toHaveClass("ant-tag-outlined", "ant-tag-cyan");
  });

  it("右键卡片打开可点菜配置弹窗", async () => {
    setViewportWidth(PC_WIDTH);
    renderSummary(buildSummary());
    fireEvent.contextMenu(screen.getAllByText("精英怪")[FIRST_CARD_INDEX]);
    expect(await screen.findByText("精英怪可点菜配置")).toBeInTheDocument();
    expect(screen.getByDisplayValue("太子")).toBeInTheDocument();
    expect(screen.getByDisplayValue("雷火太子")).toBeInTheDocument();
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
