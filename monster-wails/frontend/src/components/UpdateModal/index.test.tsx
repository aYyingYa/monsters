import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { App as AntdApp } from "antd";
import { beforeEach, describe, expect, it, vi } from "vitest";
import UpdateModal from "./index";
import { MANUAL_UPDATE_CHECK_EVENT } from "../../configs";
import type { UpdateInfo } from "../../types/App";
import {
  downloadAndApplyUpdate,
  ignoreUpdateVersion,
  onUpdateProgress,
  openExternalURL,
} from "../../services/wailsBridge";

// #region 桥接替身与测试构造

let
  availableHandler: ((info: UpdateInfo) => void) | null = null,
  progressHandler: ((percent: number) => void) | null = null;

vi.mock("../../services/wailsBridge", () => ({
  downloadAndApplyUpdate: vi.fn(),
  ignoreUpdateVersion: vi.fn(),
  onUpdateAvailable: vi.fn((cb: (info: UpdateInfo) => void) => {
    availableHandler = cb;
    return (): void => {
      availableHandler = null;
    };
  }),
  onUpdateProgress: vi.fn((cb: (percent: number) => void) => {
    progressHandler = cb;
    return (): void => {
      progressHandler = null;
    };
  }),
  openExternalURL: vi.fn(),
}));

const
  CALL_COUNT_ONCE = 1,
  DOWNLOAD_PROGRESS_PERCENT = 65,
  DOWNLOAD_PROGRESS_TEXT = "65%",
  SAMPLE_UPDATE: UpdateInfo = {
    assetName: "monster-wails-macos-arm64.zip",
    canAutoApply: true,
    checksumsUrl: "https://gitee.com/aYyingYa/monsters/releases/download/v1.3.0/checksums.txt",
    currentVersion: "1.2.6",
    downloadUrl: "https://gitee.com/aYyingYa/monsters/releases/download/v1.3.0/monster-wails-macos-arm64.zip",
    hasUpdate: true,
    latestVersion: "v1.3.0",
    publishedAt: "2026-12-11T12:00:00+08:00",
    releaseName: "v1.3.0",
    releaseNotes: "- 新增自动检查更新\n- 支持一键替换重启",
    releasePageUrl: "https://gitee.com/aYyingYa/monsters/releases/tag/v1.3.0",
  },
  /**
   * 渲染更新弹窗
   * @returns 渲染结果
   */
  renderModal = () => render(
    <AntdApp>
      <UpdateModal />
    </AntdApp>,
  );

beforeEach(() => {
  vi.clearAllMocks();
  availableHandler = null;
  progressHandler = null;
});

// #endregion

describe("UpdateModal", () => {
  it("启动自动检查事件弹出更新框，忽略此版本后持久化并关闭", async () => {
    vi.mocked(ignoreUpdateVersion).mockResolvedValue();
    renderModal();
    act(() => {
      availableHandler?.(SAMPLE_UPDATE);
    });

    expect(screen.getByText("发现新版本 v1.3.0")).toBeInTheDocument();
    expect(screen.getByText(/当前版本：v1.2.6 → 最新版本：v1.3.0/u)).toBeInTheDocument();
    expect(screen.getByText(/新增自动检查更新/u)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "忽略此版本" }));
    await waitFor(() => {
      expect(ignoreUpdateVersion).toHaveBeenCalledWith("v1.3.0");
      expect(screen.queryByText("发现新版本 v1.3.0")).not.toBeInTheDocument();
    });
  });

  it("手动检查事件触发弹窗，立即更新时调用下载替换并展示进度", () => {
    vi.mocked(downloadAndApplyUpdate).mockReturnValue(new Promise<void>(() => {
      // 模拟下载中挂起
    }));
    renderModal();
    act(() => {
      window.dispatchEvent(new CustomEvent<UpdateInfo>(MANUAL_UPDATE_CHECK_EVENT, { detail: SAMPLE_UPDATE }));
    });

    fireEvent.click(screen.getByRole("button", { name: "立即更新" }));
    expect(downloadAndApplyUpdate).toHaveBeenCalledTimes(CALL_COUNT_ONCE);
    act(() => {
      progressHandler?.(DOWNLOAD_PROGRESS_PERCENT);
    });
    expect(screen.getByText(DOWNLOAD_PROGRESS_TEXT)).toBeInTheDocument();
    expect(onUpdateProgress).toHaveBeenCalled();
  });

  it("跨版本升级按版本顺序展示累计日志和补丁版本", () => {
    renderModal();
    act(() => {
      availableHandler?.({
        ...SAMPLE_UPDATE,
        currentVersion: "1.3.0",
        latestVersion: "v1.6.0",
        releaseNotes: "## v1.6.0\n\n### 新增\n- 显示隐藏主窗口\n\n## v1.5.0\n\n### 新增\n- 切换本世界\n\n## v1.4.0\n\n### 新增\n- 重置计时\n\n## v1.3.9\n\n### 优化\n- 浮窗进程退出",
      });
    });

    expect(screen.getByRole("dialog")).toHaveTextContent(/v1\.6\.0.*显示隐藏主窗口.*v1\.5\.0.*切换本世界.*v1\.4\.0.*重置计时.*v1\.3\.9.*浮窗进程退出/u);
    expect(screen.getByText("v1.6.0")).toBeInTheDocument();
    expect(screen.getByText("v1.5.0")).toBeInTheDocument();
    expect(screen.getByText("v1.4.0")).toBeInTheDocument();
    expect(screen.getByText("v1.3.9")).toBeInTheDocument();
  });

  it("历史日志获取失败时显示不完整提示和目标版本日志", () => {
    renderModal();
    act(() => {
      window.dispatchEvent(new CustomEvent<UpdateInfo>(MANUAL_UPDATE_CHECK_EVENT, {
        detail: {
          ...SAMPLE_UPDATE,
          releaseNotes: "历史更新日志获取不完整，当前仅展示目标版本的更新日志。\n\n## v1.3.0\n\n- 新增自动检查更新",
        },
      }));
    });

    expect(screen.getByText("历史更新日志获取不完整，当前仅展示目标版本的更新日志。")).toBeInTheDocument();
    expect(screen.getByText("v1.3.0")).toBeInTheDocument();
    expect(screen.getByText("新增自动检查更新")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "立即更新" })).toBeEnabled();
  });

  it("不支持自动替换时点击前往下载调用系统浏览器打开 Release 页", () => {
    renderModal();
    act(() => {
      window.dispatchEvent(new CustomEvent<UpdateInfo>(MANUAL_UPDATE_CHECK_EVENT, {
        detail: { ...SAMPLE_UPDATE, canAutoApply: false },
      }));
    });

    fireEvent.click(screen.getByRole("button", { name: "前往下载" }));
    expect(openExternalURL).toHaveBeenCalledWith("https://gitee.com/aYyingYa/monsters/releases/tag/v1.3.0");
    expect(downloadAndApplyUpdate).not.toHaveBeenCalled();
  });
});
