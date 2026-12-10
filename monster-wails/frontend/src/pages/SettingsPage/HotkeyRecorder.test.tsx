import { fireEvent, render, screen } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { describe, expect, it, vi } from "vitest";
import HotkeyRecorder from "./HotkeyRecorder";

// #region 测试常量
const
  LABEL = "开始计时",
  RECORD_ENTRY_TEXT = "点击录制",
  RECORDING_TEXT = "按下快捷键…",
  /**
   * 渲染快捷键录制器
   * @param onChange 绑定变更回调
   * @returns 渲染结果
   */
  renderRecorder = (onChange: (binding: string) => void) => render(
    <AntdApp>
      <HotkeyRecorder label={LABEL} onChange={onChange} value="" />
    </AntdApp>
  );

// #endregion

describe("HotkeyRecorder", () => {
  it("先按修饰键保持录制并显示前缀，再按主键保存组合键", () => {
    const onChange = vi.fn();
    renderRecorder(onChange);
    fireEvent.click(screen.getByRole("button", { name: RECORD_ENTRY_TEXT }));
    expect(screen.getByRole("button", { name: RECORDING_TEXT })).toBeInTheDocument();

    fireEvent.keyDown(window, { ctrlKey: true, key: "Control" });
    expect(screen.getByRole("button", { name: "Ctrl…" })).toBeInTheDocument();
    expect(onChange).not.toHaveBeenCalled();

    fireEvent.keyDown(window, { ctrlKey: true, key: "F2" });
    expect(onChange).toHaveBeenCalledWith("Ctrl+F2");
    expect(screen.getByRole("button", { name: RECORD_ENTRY_TEXT })).toBeInTheDocument();
  });

  it("Escape 取消录制，不支持的按键不误退出录制", () => {
    const onChange = vi.fn();
    renderRecorder(onChange);
    fireEvent.click(screen.getByRole("button", { name: RECORD_ENTRY_TEXT }));

    fireEvent.keyDown(window, { key: "F1" });
    expect(onChange).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: RECORDING_TEXT })).toBeInTheDocument();

    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.getByRole("button", { name: RECORD_ENTRY_TEXT })).toBeInTheDocument();
    expect(onChange).not.toHaveBeenCalled();
  });
});
