import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import UpdateSettingsCard from "./UpdateSettingsCard";
import { MANUAL_UPDATE_CHECK_EVENT } from "../../configs";
import type { AppSettings } from "../../types/settings";
import type { UpdateInfo } from "../../types/App";
import { checkForUpdate } from "../../services/wailsBridge";

// #region 桥接替身与测试构造

vi.mock("../../services/wailsBridge", () => ({
  checkForUpdate: vi.fn(),
}));

const
  CALL_COUNT_ONCE = 1,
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
  UPDATE_AVAILABLE: UpdateInfo = {
    assetName: "pkg.zip",
    canAutoApply: true,
    checksumsUrl: "",
    currentVersion: "1.2.6",
    downloadUrl: "https://example.com/pkg.zip",
    hasUpdate: true,
    latestVersion: "v1.3.0",
    publishedAt: "",
    releaseName: "v1.3.0",
    releaseNotes: "",
    releasePageUrl: "https://gitee.com/aYyingYa/monsters/releases/tag/v1.3.0",
  };

beforeEach(() => {
  vi.clearAllMocks();
});

// #endregion

describe("UpdateSettingsCard", () => {
  it("手动检查已是最新时提示成功，不触发弹窗事件", async () => {
    vi.mocked(checkForUpdate).mockResolvedValue({ ...UPDATE_AVAILABLE, hasUpdate: false });
    const
      onSave = vi.fn<(next: AppSettings) => Promise<void>>().mockResolvedValue(),
      onManual = vi.fn();
    window.addEventListener(MANUAL_UPDATE_CHECK_EVENT, onManual);
    render(
      <AntdApp>
        <UpdateSettingsCard onSave={onSave} settings={BASE_SETTINGS} version="1.2.6" />
      </AntdApp>,
    );

    fireEvent.click(screen.getByRole("button", { name: "检查更新" }));
    await waitFor(() => {
      expect(checkForUpdate).toHaveBeenCalledWith(true);
      expect(screen.getByText("当前已是最新版本")).toBeInTheDocument();
    });
    expect(onManual).not.toHaveBeenCalled();
    window.removeEventListener(MANUAL_UPDATE_CHECK_EVENT, onManual);
  });

  it("手动检查发现新版本时派发更新弹窗事件", async () => {
    vi.mocked(checkForUpdate).mockResolvedValue(UPDATE_AVAILABLE);
    const onManual = vi.fn();
    window.addEventListener(MANUAL_UPDATE_CHECK_EVENT, onManual);
    render(
      <AntdApp>
        <UpdateSettingsCard onSave={vi.fn()} settings={BASE_SETTINGS} version="1.2.6" />
      </AntdApp>,
    );

    fireEvent.click(screen.getByRole("button", { name: "检查更新" }));
    await waitFor(() => {
      expect(onManual).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    });
    window.removeEventListener(MANUAL_UPDATE_CHECK_EVENT, onManual);
  });

  it("切换启动自动检查开关时触发保存", () => {
    const onSave = vi.fn<(next: AppSettings) => Promise<void>>().mockResolvedValue();
    render(
      <AntdApp>
        <UpdateSettingsCard onSave={onSave} settings={BASE_SETTINGS} version="1.2.6" />
      </AntdApp>,
    );

    fireEvent.click(screen.getByRole("switch"));
    expect(onSave).toHaveBeenCalledWith({ ...BASE_SETTINGS, autoCheckUpdate: false });
  });
});
