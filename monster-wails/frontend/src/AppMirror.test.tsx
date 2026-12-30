import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createElement } from "react";
import App from "./App";
import type { WindowModeInfo } from "./types/settings";
import type { FormValues } from "./types/App";
import { IDLE_TIMER_FIXTURE, SUMMARY_STUB_FIXTURE } from "./test/appFixtures";
import {
  getFormSnapshot,
  getGameDate,
  getSummary,
  getWindowMode,
  onCloseRequested,
  timerGetState,
} from "./services/wailsBridge";

// #region 桥接替身与测试夹具

vi.mock("./services/wailsBridge", () => ({
  cascadeOnTypeChange: vi.fn(),
  ensureDate: vi.fn(),
  getFormSnapshot: vi.fn(),
  getGameDate: vi.fn(),
  getSettings: vi.fn(),
  getSummary: vi.fn(),
  getWindowMode: vi.fn(),
  getWindowPosition: vi.fn(),
  listDates: vi.fn(),
  loadHistory: vi.fn(),
  loadMonsters: vi.fn(),
  onCloseRequested: vi.fn(),
  onUpdateAvailable: vi.fn(),
  onUpdateProgress: vi.fn(),
  onWorldToggled: vi.fn(),
  setActiveDate: vi.fn(),
  setTimerFormSnapshot: vi.fn(),
  setWindowPosition: vi.fn(),
  timerGetState: vi.fn(),
  timerPause: vi.fn(),
  timerReset: vi.fn(),
  timerResume: vi.fn(),
  timerStart: vi.fn(),
  updateFloatingPosition: vi.fn(),
}));

const
  /** 浮窗展示用表单快照（浊水 × 26） */
  SNAPSHOT: FormValues = { count: "26", isInCurrentWorld: true, name: "浊水", type: "精英怪" },
  /** 空取消订阅函数 */
  unsubscribe = (): void => {
    // 空取消订阅
  };

beforeEach(() => {
  vi.resetAllMocks();
  window.location.hash = "#/home";
  vi.mocked(getFormSnapshot).mockResolvedValue(SNAPSHOT);
  vi.mocked(getGameDate).mockResolvedValue("2026-12-10");
  vi.mocked(getSummary).mockResolvedValue(SUMMARY_STUB_FIXTURE);
  vi.mocked(timerGetState).mockResolvedValue(IDLE_TIMER_FIXTURE);
  vi.mocked(onCloseRequested).mockReturnValue(unsubscribe);
});

afterEach(() => {
  cleanup();
  document.body.classList.remove("floating-mode", "floating-capture-mirror");
});

// #endregion

// #region 采集镜像窗口前端形态测试

describe("App 采集镜像窗口渲染与样式类", () => {
  it("captureMirror 为 true 时渲染 FloatingPanel 计时与文字，并同时带 floating-mode 与 floating-capture-mirror 类", async () => {
    const mirrorMode: WindowModeInfo = { captureMirror: true, floating: true, version: "1.7.1" };
    vi.mocked(getWindowMode).mockResolvedValue(mirrorMode);
    render(createElement(App));
    expect(await screen.findByText("浊水 × 26")).toBeInTheDocument();
    expect(screen.getByText("00:00:00")).toBeInTheDocument();
    expect(document.body.classList.contains("floating-mode")).toBe(true);
    expect(document.body.classList.contains("floating-capture-mirror")).toBe(true);
    expect(onCloseRequested).not.toHaveBeenCalled();
  });

  it("captureMirror 为 false 的原浮窗只带 floating-mode 不带 floating-capture-mirror", async () => {
    const floatingMode: WindowModeInfo = { captureMirror: false, floating: true, version: "1.7.1" };
    vi.mocked(getWindowMode).mockResolvedValue(floatingMode);
    render(createElement(App));
    expect(await screen.findByText("浊水 × 26")).toBeInTheDocument();
    expect(document.body.classList.contains("floating-mode")).toBe(true);
    expect(document.body.classList.contains("floating-capture-mirror")).toBe(false);
  });

  it("captureMirror 缺省（undefined）的原浮窗只带 floating-mode 不带 floating-capture-mirror", async () => {
    vi.mocked(getWindowMode).mockResolvedValue({ floating: true, version: "1.7.1" });
    render(createElement(App));
    expect(await screen.findByText("浊水 × 26")).toBeInTheDocument();
    expect(document.body.classList.contains("floating-mode")).toBe(true);
    expect(document.body.classList.contains("floating-capture-mirror")).toBe(false);
  });
});

// #endregion
