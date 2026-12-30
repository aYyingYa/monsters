import { render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import SettingsPage from "./index";
import type { AppSettings } from "../../types/settings";

// #region 桥接替身与测试数据

vi.mock("../../services/wailsBridge", () => ({
  getSettings: vi.fn(),
  getWindowMode: vi.fn(),
  loadHistory: vi.fn(),
  onCloseRequested: vi.fn(),
  onUpdateAvailable: vi.fn(),
  onUpdateProgress: vi.fn(),
  saveDishConfig: vi.fn(),
  setFloatingCaptureMirror: vi.fn(),
  setFloatingCaptureMirrorGreenScreen: vi.fn(),
}));

import {
  getSettings,
  getWindowMode,
  loadHistory,
  onCloseRequested,
  onUpdateAvailable,
  onUpdateProgress,
} from "../../services/wailsBridge";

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
  HOTKEY_ROW_COUNT = 6,
  unsubscribe = (): void => {
    // 空取消订阅
  };

// #endregion

describe("SettingsPage 全局快捷键配置", () => {
  it("渲染重置计时快捷键行与全部录制入口", async () => {
    vi.mocked(getSettings).mockResolvedValue(BASE_SETTINGS);
    vi.mocked(loadHistory).mockResolvedValue({
      dishItems: [],
      dishRowTitle: "可点菜：",
      formDefaults: { countByName: {}, nameByType: {} },
      nameMonsterMap: {},
      nameOrder: [],
    });
    vi.mocked(getWindowMode).mockResolvedValue({ floating: false, version: "1.3.9" });
    vi.mocked(onCloseRequested).mockReturnValue(unsubscribe);
    vi.mocked(onUpdateAvailable).mockReturnValue(unsubscribe);
    vi.mocked(onUpdateProgress).mockReturnValue(unsubscribe);
    render(<SettingsPage />);

    await waitFor(() => {
      expect(screen.getByText("重置计时")).toBeInTheDocument();
      expect(screen.getByText("显示 / 隐藏主窗口")).toBeInTheDocument();
    });
    expect(screen.getAllByText("点击录制")).toHaveLength(HOTKEY_ROW_COUNT);
  });
});
