import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import CaptureMirrorRow from "./CaptureMirrorRow";
import { SETTINGS_FLOATING_CAPTURE_MIRROR_LABEL } from "../../configs";
import type { AppSettings } from "../../types/settings";
import { setFloatingCaptureMirror } from "../../services/wailsBridge";

// #region 桥接替身与测试夹具

vi.mock("../../services/wailsBridge", () => ({
  setFloatingCaptureMirror: vi.fn(),
}));

const
  /** 测试基础设置（floatingMode 为 false 时镜像开关也应独立可用） */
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
   * 渲染采集镜像开关行
   * @param checked 当前开关状态
   * @param onSaved 保存成功回调
   * @returns 渲染结果
   */
  renderRow = (checked: boolean, onSaved: (next: AppSettings) => void) => render(
    <AntdApp>
      <CaptureMirrorRow checked={checked} onSaved={onSaved} />
    </AntdApp>,
  );

beforeEach(() => {
  vi.clearAllMocks();
});

// #endregion

describe("CaptureMirrorRow 采集镜像窗开关", () => {
  it("不依赖浮窗模式即可独立开启，调用 SetFloatingCaptureMirror 后回调最新设置", async () => {
    const
      /** 保存成功回调替身 */
      onSaved = vi.fn<(next: AppSettings) => void>(),
      /** 期望回调与落盘的最新设置 */
      expectedSettings: AppSettings = { ...BASE_SETTINGS, floatingCaptureMirror: true };
    vi.mocked(setFloatingCaptureMirror).mockResolvedValue(expectedSettings);
    renderRow(false, onSaved);
    expect(screen.getByText(SETTINGS_FLOATING_CAPTURE_MIRROR_LABEL)).toBeInTheDocument();
    expect(screen.getByRole("switch")).not.toBeChecked();
    expect(screen.getByRole("switch")).toBeEnabled();
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(onSaved).toHaveBeenCalledWith(expectedSettings);
    });
    expect(setFloatingCaptureMirror).toHaveBeenCalledWith(true);
  });

  it("桥接保存失败时不触发 onSaved 回调", async () => {
    const onSaved = vi.fn<(next: AppSettings) => void>();
    vi.mocked(setFloatingCaptureMirror).mockRejectedValue(new Error("模拟保存失败"));
    renderRow(false, onSaved);
    fireEvent.click(screen.getByRole("switch"));
    await waitFor(() => {
      expect(setFloatingCaptureMirror).toHaveBeenCalledWith(true);
    });
    expect(onSaved).not.toHaveBeenCalled();
  });
});
