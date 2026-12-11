import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import {
  COUNT_FIELD_LABEL,
  ELITE_COUNT_LATEST,
  ELITE_COUNT_MIDDLE,
  ELITE_COUNT_OLD,
  ELITE_NAME,
  NAME_FIELD_LABEL,
  NORMAL_NAME,
  NORMAL_TYPE,
  TYPE_FIELD_LABEL,
  renderPcFormItems,
} from "./testUtils";
import type { NameMonsterMap } from "../../types/App";
import { cascadeOnNameSelect, cascadeOnTypeChange } from "../../services/wailsBridge";
import { WHEEL_COOLDOWN_MS } from "../../utils/wheelCycle";

// #region 桥接替身与测试常量

vi.mock("../../services/wailsBridge", () => ({
  cascadeOnNameSelect: vi.fn(),
  cascadeOnTypeChange: vi.fn(),
}));

let mockNowMs = 100000;

const
  CALL_COUNT_ONCE = 1,
  WHEEL_DOWN = 120,
  WHEEL_UP = -120,
  TWO_ELITE_MAP: NameMonsterMap = {
    [ELITE_NAME]: { counts: [ELITE_COUNT_LATEST, ELITE_COUNT_MIDDLE, ELITE_COUNT_OLD], type: "精英怪" },
    新月铁: { counts: ["35"], type: "精英怪" },
  },
  RESET_TOOLTIP = "重置计时",
  BASE_TIME = 100000,
  /**
   * 推进时间超过冷却期后触发滚轮
   * @param element 目标输入框
   * @param deltaY 滚轮纵向增量
   */
  wheelAfterCooldown = (element: Element, deltaY: number): void => {
    mockNowMs += WHEEL_COOLDOWN_MS;
    fireEvent.wheel(element, { deltaY });
  },
  /**
   * 渲染带计时的表单并点击重置图标与确认按钮
   * @param onResetTimer 重置计时回调
   */
  clickResetAndConfirm = async (onResetTimer: () => Promise<void>): Promise<void> => {
    renderPcFormItems({ elapsedMs: 5000, onResetTimer });
    fireEvent.click(screen.getByRole("button", { name: RESET_TOOLTIP }));
    const confirmButton = await screen.findByRole("button", { name: /^确\s*认$/u });
    fireEvent.click(confirmButton);
  };

beforeEach(() => {
  vi.clearAllMocks();
  mockNowMs = BASE_TIME;
  vi.spyOn(Date, "now").mockImplementation(() => mockNowMs);
  vi.mocked(cascadeOnTypeChange).mockResolvedValue({
    count: "100",
    name: NORMAL_NAME,
    toastText: "",
    type: NORMAL_TYPE,
  });
  vi.mocked(cascadeOnNameSelect).mockResolvedValue({
    count: ELITE_COUNT_LATEST,
    name: ELITE_NAME,
    toastText: "",
    type: "精英怪",
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

// #endregion

describe("FormItems 滚轮切换与计时重置", () => {
  it("类型输入框向下滚切换为小怪并触发级联", async () => {
    renderPcFormItems();
    fireEvent.wheel(screen.getByLabelText(TYPE_FIELD_LABEL), { deltaY: WHEEL_DOWN });
    await waitFor(() => {
      expect(cascadeOnTypeChange).toHaveBeenCalledWith(NORMAL_TYPE);
    });
  });

  it("名称输入框滚轮在同类名称间切换并触发级联", async () => {
    renderPcFormItems({ nameMonsterMap: TWO_ELITE_MAP, nameOrder: [ELITE_NAME, "新月铁"] });
    const nameInput = screen.getByLabelText(NAME_FIELD_LABEL);
    wheelAfterCooldown(nameInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(nameInput).toHaveValue(ELITE_NAME);
    });
    wheelAfterCooldown(nameInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(cascadeOnNameSelect).toHaveBeenCalledWith("新月铁");
    });
  });

  it("数量输入框滚轮在历史数量间循环切换", async () => {
    renderPcFormItems();
    const
      nameInput = screen.getByLabelText(NAME_FIELD_LABEL),
      countInput = screen.getByLabelText(COUNT_FIELD_LABEL);
    wheelAfterCooldown(nameInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_LATEST);
    });
    wheelAfterCooldown(countInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_OLD);
    });
    wheelAfterCooldown(countInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_MIDDLE);
    });
    wheelAfterCooldown(countInput, WHEEL_UP);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_OLD);
    });
  });

  it("冷却期内连续滚轮只切换一次", async () => {
    renderPcFormItems();
    const
      nameInput = screen.getByLabelText(NAME_FIELD_LABEL),
      countInput = screen.getByLabelText(COUNT_FIELD_LABEL);
    wheelAfterCooldown(nameInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_LATEST);
    });
    wheelAfterCooldown(countInput, WHEEL_DOWN);
    await waitFor(() => {
      expect(countInput).toHaveValue(ELITE_COUNT_OLD);
    });
    fireEvent.wheel(countInput, { deltaY: WHEEL_DOWN });
    expect(countInput).toHaveValue(ELITE_COUNT_OLD);
  });

  it("有计时时点击重置图标并确认后触发 onResetTimer", async () => {
    const onResetTimer = vi.fn(() => Promise.resolve());
    await clickResetAndConfirm(onResetTimer);
    await waitFor(() => {
      expect(onResetTimer).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
  });

  it("仅有一个选项时滚轮仍调用 preventDefault 阻止页面滚动", () => {
    renderPcFormItems();
    const
      nameInput = screen.getByLabelText(NAME_FIELD_LABEL),
      wheelEvent = new WheelEvent("wheel", {
        bubbles: true,
        cancelable: true,
        deltaY: WHEEL_DOWN,
      });
    nameInput.dispatchEvent(wheelEvent);
    expect(wheelEvent.defaultPrevented).toBe(true);
  });

  it("空闲且零计时时重置按钮禁用", () => {
    const onResetTimer = vi.fn(() => Promise.resolve());
    renderPcFormItems({ elapsedMs: 0, onResetTimer });
    expect(screen.getByRole("button", { name: RESET_TOOLTIP })).toBeDisabled();
  });
});
