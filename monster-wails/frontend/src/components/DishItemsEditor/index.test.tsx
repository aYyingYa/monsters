import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { describe, expect, it, vi } from "vitest";
import type { DishItem } from "../../types/App";
import DishItemsEditor from "./index";

// #region 可点菜编辑器测试

type SaveMock = ReturnType<typeof vi.fn<(rowTitle: string, items: DishItem[]) => Promise<void>>>;

const
  CALL_COUNT_ONCE = 1,
  FIRST_INDEX = 0,
  TITLE_ARG_INDEX = 0,
  ITEMS_ARG_INDEX = 1,
  /**
   * 渲染可点菜编辑器
   * @param onSave 保存回调
   */
  renderEditor = (onSave: SaveMock): void => {
    render(
      <AntdApp>
        <DishItemsEditor
          items={[]}
          monsterNameOptions={["雷火太子"]}
          monsterType="精英怪"
          onSave={onSave}
          rowTitle="可点菜"
        />
      </AntdApp>
    );
  },
  /**
   * 修改可点菜字样并添加一行可点菜后点击保存
   */
  fillAndSubmit = (): void => {
    fireEvent.change(screen.getByLabelText("可点菜字样"), { target: { value: "今日菜单" } });
    fireEvent.click(screen.getByRole("button", { name: /添加可点菜/u }));
    const
      labelInput = screen.getByLabelText("展示名称（如：太子）"),
      monsterInput = screen.getByLabelText("对应怪物名称（如：雷火太子）");
    fireEvent.change(labelInput, { target: { value: "太子" } });
    fireEvent.change(monsterInput, { target: { value: "雷火太子" } });
    fireEvent.click(screen.getByRole("button", { name: "保 存" }));
  },
  /**
   * 断言首次保存调用的字样与可点菜内容
   * @param onSave 保存回调
   */
  expectFirstCallSaved = (onSave: SaveMock): void => {
    const call = vi.mocked(onSave).mock.calls[FIRST_INDEX];
    if (!call) {
      throw new Error("未触发保存");
    }
    expect(call[TITLE_ARG_INDEX]).toBe("今日菜单");
    expect(call[ITEMS_ARG_INDEX][FIRST_INDEX]?.label).toBe("太子");
    expect(call[ITEMS_ARG_INDEX][FIRST_INDEX]?.monsterName).toBe("雷火太子");
  };

describe("DishItemsEditor", () => {
  it("支持修改可点菜字样，手动输入对应怪物名称后与展示名独立保存", async () => {
    const onSave = vi.fn<(rowTitle: string, items: DishItem[]) => Promise<void>>(() => Promise.resolve());
    renderEditor(onSave);
    fillAndSubmit();

    await waitFor(() => {
      expect(onSave).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
    expectFirstCallSaved(onSave);
  });
});
