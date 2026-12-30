import { fireEvent, render, screen } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { describe, expect, it, vi } from "vitest";
import CloseBehaviorCard from "./CloseBehaviorCard";
import type { AppSettings } from "../../types/settings";

// #region 测试构造

const
  BASE_SETTINGS: AppSettings = {
    autoCheckUpdate: true,
    closeAction: "tray",
    floatingCaptureMirror: false,
    floatingClickThrough: false,
    floatingMode: false,
    hotkeys: {},
    ignoredUpdateVersion: "",
    notifyDurationMs: 800,
    notifyOnHotkey: true,
    notifyOnLimitReached: true,
    notifyOnTimerEnd: true,
    rememberCloseAction: false,
  },
  /**
   * 渲染关闭行为卡片
   * @param onSave 保存回调
   * @returns 渲染结果
   */
  renderCard = (onSave: (next: AppSettings) => Promise<void>) => render(
    <AntdApp>
      <CloseBehaviorCard onSave={onSave} settings={BASE_SETTINGS} />
    </AntdApp>
  );

// #endregion

describe("CloseBehaviorCard", () => {
  it("切换关闭按钮行为为直接关闭时触发保存", () => {
    const onSave = vi.fn(() => Promise.resolve());
    renderCard(onSave);
    fireEvent.click(screen.getByRole("radio", { name: "直接关闭" }));
    expect(onSave).toHaveBeenCalledWith({ ...BASE_SETTINGS, closeAction: "quit" });
  });

  it("开启记住选择开关时触发保存", () => {
    const onSave = vi.fn(() => Promise.resolve());
    renderCard(onSave);
    fireEvent.click(screen.getByRole("switch"));
    expect(onSave).toHaveBeenCalledWith({ ...BASE_SETTINGS, rememberCloseAction: true });
  });
});
