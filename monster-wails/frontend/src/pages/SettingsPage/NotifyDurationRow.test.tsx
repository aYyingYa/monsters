import { fireEvent, render, screen } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { describe, expect, it, vi } from "vitest";
import NotifyDurationRow from "./NotifyDurationRow";

// #region 测试常量与构造

const
  LABEL = "通知显示时长",
  DEFAULT_DURATION = 800,
  UPDATED_DURATION = 1200,
  BELOW_MIN_DURATION_TEXT = "50",
  /**
   * 渲染通知显示时长配置行并返回数字输入框
   * @param value 当前时长
   * @param onSave 保存回调
   * @returns 时长数字输入框
   */
  renderRow = (value: number, onSave: (durationMs: number) => void): HTMLElement => {
    render(
      <AntdApp>
        <NotifyDurationRow label={LABEL} onSave={onSave} value={value} />
      </AntdApp>
    );
    return screen.getByRole("spinbutton");
  },
  /**
   * 断言非法输入提交后回退原值且不触发保存
   * @param rawValue 原始输入字符串
   * @param submit 提交动作
   */
  expectInvalidRevert = (rawValue: string, submit: (input: HTMLElement) => void): void => {
    const
      onSave = vi.fn(),
      input = renderRow(DEFAULT_DURATION, onSave);
    fireEvent.change(input, { target: { value: rawValue } });
    submit(input);
    expect(onSave).not.toHaveBeenCalled();
    expect(input).toHaveValue(String(DEFAULT_DURATION));
  };

// #endregion

describe("NotifyDurationRow", () => {
  it("展示当前通知时长，回车后保存合法新值", () => {
    const
      onSave = vi.fn(),
      input = renderRow(DEFAULT_DURATION, onSave);
    expect(input).toHaveValue(String(DEFAULT_DURATION));

    fireEvent.change(input, { target: { value: String(UPDATED_DURATION) } });
    expect(onSave).not.toHaveBeenCalled();
    fireEvent.keyDown(input, { key: "Enter" });
    expect(onSave).toHaveBeenCalledWith(UPDATED_DURATION);
  });

  it("失焦时保存合法新值，未变更时不重复保存", () => {
    const
      onSave = vi.fn(),
      input = renderRow(DEFAULT_DURATION, onSave);
    fireEvent.blur(input);
    expect(onSave).not.toHaveBeenCalled();

    fireEvent.change(input, { target: { value: String(UPDATED_DURATION) } });
    fireEvent.blur(input);
    expect(onSave).toHaveBeenCalledWith(UPDATED_DURATION);
  });

  it("清空输入失焦后回退为当前值且不保存", () => {
    expectInvalidRevert("", (input) => {
      fireEvent.blur(input);
    });
  });

  it("越界输入回车后回退为当前值且不保存", () => {
    expectInvalidRevert(BELOW_MIN_DURATION_TEXT, (input) => {
      fireEvent.keyDown(input, { key: "Enter" });
    });
  });
});
