import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { describe, expect, it, vi } from "vitest";
import MonsterTable from "./index";
import type { MonsterType } from "../../configs";
import type { Monster } from "../../types/App";

// #region 测试常量与构造

const
  TOTAL_MONSTERS = 13,
  ELITE_MONSTERS = 10,
  NORMAL_MONSTERS = 3,
  MATCHED_SUBSTRING_COUNT = 3,
  TYPE_COLUMN_TITLE = "怪物类型",
  NAME_COLUMN_TITLE = "怪物名称",
  NAME_FILTER_PLACEHOLDER = "输入名称关键字",
  DEFAULT_MONSTER_COUNT = 10,
  BASE_TIMESTAMP = 1700000000000,
  TIME_STEP_MS = 1000,
  SECOND_PAGE_ITEM_SELECTOR = ".ant-pagination-item-2",
  FIRST_PAGE_ACTIVE_SELECTOR = ".ant-pagination-item-1.ant-pagination-item-active",
  SECOND_PAGE_ACTIVE_SELECTOR = ".ant-pagination-item-2.ant-pagination-item-active",
  FILTER_TRIGGER_SELECTOR = ".ant-table-filter-trigger",
  FILTER_OK_SELECTOR = ".ant-table-filter-dropdown-btns .ant-btn-primary",
  NORMAL_TYPE_TEXT = "小怪",
  ELITE_TYPE_TEXT = "精英怪",
  NORMAL_NAME_PATTERN = /^小怪-\d+$/u,
  ELITE_NAME_PATTERN = /^精英-\d+$/u,
  /**
   * 按序号生成怪物名称与类型
   * @param index 记录下标
   * @returns 名称与类型
   */
  resolveTypeAndName = (index: number): { name: string; type: MonsterType } => {
    if (index < NORMAL_MONSTERS) {
      return { name: `小怪-${index}`, type: NORMAL_TYPE_TEXT };
    }
    return { name: `精英-${index}`, type: ELITE_TYPE_TEXT };
  },
  /**
   * 构造测试怪物记录
   * @param count 记录总数
   * @returns 精英怪与小怪混合列表
   */
  buildMonsters = (count: number): Monster[] =>
    Array.from({ length: count }, (_unused, index) => {
      const { name, type } = resolveTypeAndName(index);
      return {
        count: DEFAULT_MONSTER_COUNT,
        id: `monster-${index}`,
        isInCurrentWorld: true,
        name,
        time: BASE_TIMESTAMP + index * TIME_STEP_MS,
        type,
        usedTime: 0,
      };
    }),
  /**
   * 渲染怪物表格
   * @returns 渲染结果
   */
  renderTable = () => render(
    <AntdApp>
      <MonsterTable
        monsters={buildMonsters(TOTAL_MONSTERS)}
        onDelete={vi.fn()}
        onEdit={vi.fn()}
        onTableChange={vi.fn()}
        sortInfo={null}
      />
    </AntdApp>
  ),
  /**
   * 点击必填元素
   * @param element 目标元素
   */
  clickRequired = (element: Element | null): void => {
    if (!element) {
      throw new Error("目标元素不存在");
    }
    fireEvent.click(element);
  },
  /**
   * 点击分页项内部的链接元素（antd v6 将点击事件绑定在内部 a 标签上）
   * @param container 渲染容器
   * @param selector 分页项选择器
   */
  clickPageLink = (container: HTMLElement, selector: string): void => {
    const item = container.querySelector(selector);
    clickRequired(item?.querySelector("a") ?? item);
  },
  /**
   * 在已打开的筛选面板中勾选类型并确认
   * @param typeText 怪物类型文案
   */
  confirmTypeFilter = async (typeText: string): Promise<void> => {
    const
      optionText = await screen.findByText(typeText, { selector: ".ant-dropdown-menu-item span" }),
      okButton = document.querySelector(FILTER_OK_SELECTOR);
    clickRequired(optionText.closest(".ant-dropdown-menu-item"));
    clickRequired(okButton);
  },
  /**
   * 按列标题查找该列的筛选触发器
   * @param columnTitle 列标题
   * @returns 筛选触发器元素
   */
  findColumnFilterTrigger = (columnTitle: string): Element | null => {
    const triggers = screen
      .getAllByText(columnTitle)
      .map((node) => node.closest("th")?.querySelector(FILTER_TRIGGER_SELECTOR) ?? null);
    return triggers.find((element) => element !== null) ?? null;
  },
  /**
   * 按怪物类型筛选指定选项
   * @param _container 渲染容器（保留参数兼容调用）
   * @param typeText 怪物类型文案
   */
  filterByType = async (_container: HTMLElement, typeText: string): Promise<void> => {
    clickRequired(findColumnFilterTrigger(TYPE_COLUMN_TITLE));
    await confirmTypeFilter(typeText);
  },
  /**
   * 打开名称列筛选框
   * @returns 名称关键字输入框
   */
  openNameFilter = (): Promise<HTMLElement> => {
    clickRequired(findColumnFilterTrigger(NAME_COLUMN_TITLE));
    return screen.findByPlaceholderText(NAME_FILTER_PLACEHOLDER);
  },
  /**
   * 在名称列筛选框中输入关键字并回车确认
   * @param container 渲染容器
   * @param keyword 名称关键字
   */
  submitNameFilter = async (_container: HTMLElement, keyword: string): Promise<void> => {
    const input = await openNameFilter();
    fireEvent.change(input, { target: { value: keyword } });
    fireEvent.keyDown(input, { key: "Enter" });
  };

// #endregion

describe("MonsterTable", () => {
  it("未筛选时按全部数据计算总条数与页码", () => {
    const { container } = renderTable();
    expect(screen.getByText(`共 ${TOTAL_MONSTERS} 条`)).toBeInTheDocument();
    expect(container.querySelector(SECOND_PAGE_ITEM_SELECTOR)).not.toBeNull();
    expect(screen.getAllByText(ELITE_NAME_PATTERN)).toHaveLength(ELITE_MONSTERS);
  });

  it("第 2 页筛选为小怪后回到第 1 页，总数与页码按过滤结果计算", async () => {
    const { container } = renderTable();
    clickPageLink(container, SECOND_PAGE_ITEM_SELECTOR);
    await waitFor(() => {
      expect(container.querySelector(SECOND_PAGE_ACTIVE_SELECTOR)).not.toBeNull();
    });

    await filterByType(container, NORMAL_TYPE_TEXT);

    await waitFor(() => {
      expect(screen.getByText(`共 ${NORMAL_MONSTERS} 条`)).toBeInTheDocument();
    });
    expect(container.querySelector(SECOND_PAGE_ITEM_SELECTOR)).toBeNull();
    expect(container.querySelector(FIRST_PAGE_ACTIVE_SELECTOR)).not.toBeNull();
    expect(screen.getAllByText(NORMAL_NAME_PATTERN)).toHaveLength(NORMAL_MONSTERS);
  });

  it("名称列输入关键字模糊筛选后按匹配条数分页", async () => {
    const { container } = renderTable();
    await submitNameFilter(container, "精英-1");

    await waitFor(() => {
      expect(screen.getByText(`共 ${MATCHED_SUBSTRING_COUNT} 条`)).toBeInTheDocument();
    });
    expect(container.querySelector(SECOND_PAGE_ITEM_SELECTOR)).toBeNull();
    expect(screen.getByText("精英-12")).toBeInTheDocument();
    expect(screen.getByText("精英-10")).toBeInTheDocument();
    expect(screen.queryByText("精英-9")).toBeNull();
  });
});
