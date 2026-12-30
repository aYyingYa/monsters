import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import FrameStreamRow from "./FrameStreamRow";
import { SETTINGS_FRAME_STREAM_LABEL } from "../../configs";
import type { AppSettings } from "../../types/settings";
import { setFrameStreamEnabled } from "../../services/wailsBridge";

// #region 桥接替身与测试夹具

vi.mock("../../services/wailsBridge", () => ({
  setFrameStreamEnabled: vi.fn(),
}));

const
  /** 测试基础设置（floatingMode 为 false 时应用帧直出开关也应独立可用） */
  BASE_SETTINGS: AppSettings = {
    autoCheckUpdate: true,
    closeAction: "tray",
    floatingClickThrough: false,
    floatingMode: false,
    frameStreamEnabled: false,
    hotkeys: {},
    ignoredUpdateVersion: "",
    notifyDurationMs: 800,
    notifyOnHotkey: true,
    notifyOnLimitReached: true,
    notifyOnTimerEnd: true,
    rememberCloseAction: false,
  },
  /**
   * 渲染应用帧直出开关行
   * @param checked 当前开关状态
   * @param onSaved 保存成功回调
   * @returns 渲染结果
   */
  renderRow = (checked: boolean, onSaved: (next: AppSettings) => void) => render(
    <AntdApp>
      <FrameStreamRow checked={checked} onSaved={onSaved} />
    </AntdApp>,
  );

beforeEach(() => {
  vi.clearAllMocks();
});

// #endregion

describe("FrameStreamRow 应用帧直出开关", () => {
  it("不依赖浮窗模式即可独立开启，调用 SetFrameStreamEnabled 后回调最新设置", async () => {
    const
      /** 保存成功回调替身 */
      onSaved = vi.fn<(next: AppSettings) => void>(),
      /** 期望回调与落盘的最新设置 */
      expectedSettings: AppSettings = { ...BASE_SETTINGS, frameStreamEnabled: true };
    vi.mocked(setFrameStreamEnabled).mockResolvedValue(expectedSettings);
    renderRow(false, onSaved);
    expect(screen.getByText(SETTINGS_FRAME_STREAM_LABEL)).toBeInTheDocument();
    expect(screen.getByRole("switch")).not.toBeChecked();
    expect(screen.getByRole("switch")).toBeEnabled();
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(onSaved).toHaveBeenCalledWith(expectedSettings);
    });
    expect(setFrameStreamEnabled).toHaveBeenCalledWith(true);
  });

  it("桥接保存失败时不触发 onSaved 回调", async () => {
    const onSaved = vi.fn<(next: AppSettings) => void>();
    vi.mocked(setFrameStreamEnabled).mockRejectedValue(new Error("模拟保存失败"));
    renderRow(false, onSaved);
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(setFrameStreamEnabled).toHaveBeenCalledWith(true);
    });
    expect(onSaved).not.toHaveBeenCalled();
  });
});
