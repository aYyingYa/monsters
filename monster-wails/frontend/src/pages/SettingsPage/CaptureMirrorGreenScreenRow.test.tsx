import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import CaptureMirrorGreenScreenRow from "./CaptureMirrorGreenScreenRow";
import { SETTINGS_FLOATING_CAPTURE_MIRROR_GREEN_LABEL } from "../../configs";
import type { AppSettings } from "../../types/settings";
import { setFloatingCaptureMirrorGreenScreen } from "../../services/wailsBridge";

// #region 桥接替身与测试夹具

vi.mock("../../services/wailsBridge", () => ({
  setFloatingCaptureMirrorGreenScreen: vi.fn(),
}));

const
  /** 测试基础设置 */
  BASE_SETTINGS: AppSettings = {
    autoCheckUpdate: true,
    closeAction: "tray",
    floatingCaptureMirror: true,
    floatingCaptureMirrorGreenScreen: false,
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
   * 渲染绿幕开关行
   * @param checked 当前开关状态
   * @param onSaved 保存成功回调
   * @returns 渲染结果
   */
  renderRow = (checked: boolean, onSaved: (next: AppSettings) => void) => render(
    <AntdApp>
      <CaptureMirrorGreenScreenRow checked={checked} onSaved={onSaved} />
    </AntdApp>,
  );

beforeEach(() => {
  vi.clearAllMocks();
});

// #endregion

describe("CaptureMirrorGreenScreenRow 采集镜像绿幕底色开关", () => {
  it("点击开关调用 SetFloatingCaptureMirrorGreenScreen 并回调最新设置", async () => {
    const
      onSaved = vi.fn<(next: AppSettings) => void>(),
      expectedSettings: AppSettings = { ...BASE_SETTINGS, floatingCaptureMirrorGreenScreen: true };
    vi.mocked(setFloatingCaptureMirrorGreenScreen).mockResolvedValue(expectedSettings);
    renderRow(false, onSaved);
    expect(screen.getByText(SETTINGS_FLOATING_CAPTURE_MIRROR_GREEN_LABEL)).toBeInTheDocument();
    expect(screen.getByRole("switch")).not.toBeChecked();
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(onSaved).toHaveBeenCalledWith(expectedSettings);
    });
    expect(setFloatingCaptureMirrorGreenScreen).toHaveBeenCalledWith(true);
  });

  it("保存失败时不触发 onSaved 回调", async () => {
    const onSaved = vi.fn<(next: AppSettings) => void>();
    vi.mocked(setFloatingCaptureMirrorGreenScreen).mockRejectedValue(new Error("模拟保存失败"));
    renderRow(false, onSaved);
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(setFloatingCaptureMirrorGreenScreen).toHaveBeenCalledWith(true);
    });
    expect(onSaved).not.toHaveBeenCalled();
  });
});
