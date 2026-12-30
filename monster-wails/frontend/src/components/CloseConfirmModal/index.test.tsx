import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import CloseConfirmModal from "./index";
import type { AppSettings } from "../../types/settings";
import {
  confirmQuit,
  getSettings,
  hideMainWindow,
} from "../../services/wailsBridge";

// #region 桥接替身

vi.mock("../../services/wailsBridge", () => ({
  confirmQuit: vi.fn(),
  getSettings: vi.fn(),
  hideMainWindow: vi.fn(),
}));

const
  CALL_COUNT_ONCE = 1,
  DEFAULT_SETTINGS: AppSettings = {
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
   * 渲染关闭确认弹窗
   * @param onCancel 取消回调
   * @returns 渲染结果
   */
  renderModal = (onCancel: () => void) => render(
    <AntdApp>
      <CloseConfirmModal onCancel={onCancel} open />
    </AntdApp>
  );

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(getSettings).mockResolvedValue(DEFAULT_SETTINGS);
});

// #endregion

describe("CloseConfirmModal", () => {
  it("默认选中隐藏至托盘，勾选记住选择后调用 hideMainWindow(true)", async () => {
    const onCancel = vi.fn();
    vi.mocked(hideMainWindow).mockResolvedValue();
    renderModal(onCancel);
    await waitFor(() => {
      expect(screen.getByRole("radio", { name: "隐藏至托盘" })).toBeChecked();
    });

    fireEvent.click(screen.getByRole("checkbox", { name: "记住选择，下次不再询问" }));
    fireEvent.click(screen.getByRole("button", { name: "确 定" }));
    await waitFor(() => {
      expect(hideMainWindow).toHaveBeenCalledWith(true);
    });
    expect(confirmQuit).not.toHaveBeenCalled();
    expect(onCancel).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
  });

  it("选择直接关闭且不记住时调用 confirmQuit(false)", async () => {
    const onCancel = vi.fn();
    vi.mocked(confirmQuit).mockResolvedValue();
    renderModal(onCancel);
    await waitFor(() => {
      expect(screen.getByRole("radio", { name: "隐藏至托盘" })).toBeChecked();
    });

    fireEvent.click(screen.getByRole("radio", { name: "直接关闭" }));
    fireEvent.click(screen.getByRole("button", { name: "确 定" }));
    await waitFor(() => {
      expect(confirmQuit).toHaveBeenCalledWith(false);
    });
    expect(hideMainWindow).not.toHaveBeenCalled();
  });

  it("取消时不触发任何关闭行为", () => {
    const onCancel = vi.fn();
    renderModal(onCancel);
    fireEvent.click(screen.getByRole("button", { name: "取 消" }));
    expect(onCancel).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    expect(hideMainWindow).not.toHaveBeenCalled();
    expect(confirmQuit).not.toHaveBeenCalled();
  });
});
