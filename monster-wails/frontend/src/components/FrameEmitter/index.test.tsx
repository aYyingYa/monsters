import { act, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import FrameEmitter from "./index";
import { toCanvas } from "html-to-image";
import { uint8BytesToBase64 } from "./frameUtils";
import type { AppSettings } from "../../types/settings";
import { getSettings, onCaptureFrameTick, pushCaptureFrame } from "../../services/wailsBridge";
import { reportDebugLog } from "../../utils/debugLogger";

// #region 模块替身声明

vi.mock("../../services/wailsBridge", () => ({
  getSettings: vi.fn(),
  onCaptureFrameTick: vi.fn(),
  pushCaptureFrame: vi.fn(),
}));

vi.mock("../../utils/debugLogger", () => ({
  formatDebugError: vi.fn(() => "格式化后的模拟错误"),
  reportDebugLog: vi.fn(),
}));

vi.mock("html-to-image", () => ({
  toCanvas: vi.fn(),
}));

vi.mock("../FloatingPanel", async () => {
  const { createElement } = await import("react");
  return {
    default: () => createElement("div", { "data-testid": "mock-floating-panel" }, "模拟浮窗面板"),
  };
});

// #endregion

// #region 常量与测试辅助函数

const
  /** 单次预期调用次数 */
  CALL_ONCE = 1,
  /** 两次预期调用次数 */
  CALL_TWICE = 2,
  /** 三次预期调用次数 */
  CALL_THREE = 3,
  /** 异步等待超时（毫秒） */
  ASYNC_TIMEOUT_MS = 3000,
  /** 等待配置 */
  WAIT_OPTIONS = { timeout: ASYNC_TIMEOUT_MS },
  /** 模拟画布物理宽度（340*2） */
  CANVAS_PIXEL_WIDTH = 680,
  /** 模拟画布物理高度（240*2） */
  CANVAS_PIXEL_HEIGHT = 480,
  /** 每像素字节数 */
  BYTES_PER_PIXEL = 4,
  /** 数组首字节下标 */
  FIRST_BYTE_INDEX = 0,
  /** 数值零 */
  ZERO = 0,
  /** 数值一 */
  ONE = 1,
  /** 面板测试标识 */
  PANEL_TEST_ID = "mock-floating-panel",
  /** 基础设置夹具 */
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
  /** 节拍回调持有引用（由 onCaptureFrameTick mock 写入最新回调） */
  tickRef: { current: () => void } = {
    current: () => {
      // 默认空回调，订阅后覆盖
    },
  },
  /**
   * 构建指定像素内容的模拟画布（2D getImageData 返回给定像素字节）
   * @param pixelBytes RGBA 像素字节
   * @returns 模拟 HTMLCanvasElement
   */
  buildCanvasStub = (pixelBytes: Uint8Array): HTMLCanvasElement => ({
    getContext: () => ({
      getImageData: () => ({ data: pixelBytes }),
    }),
    height: CANVAS_PIXEL_HEIGHT,
    width: CANVAS_PIXEL_WIDTH,
  }) as unknown as HTMLCanvasElement,
  /**
   * 构造默认测试像素（长度为画布宽*高*4，首像素带可指定颜色值）
   * @param firstRed 首像素红通道值
   * @returns 像素字节数组
   */
  buildPixels = (firstRed: number): Uint8Array => {
    const pixels = new Uint8Array(CANVAS_PIXEL_WIDTH * CANVAS_PIXEL_HEIGHT * BYTES_PER_PIXEL);
    pixels[FIRST_BYTE_INDEX] = firstRed;
    pixels[BYTES_PER_PIXEL - ONE] = CANVAS_PIXEL_WIDTH / BYTES_PER_PIXEL;
    return pixels;
  },
  /**
   * 触发一次节拍并刷新微任务队列
   */
  emitTick = async (): Promise<void> => {
    await act(async (): Promise<void> => {
      tickRef.current();
      await Promise.resolve();
    });
  },
  /**
   * 配置开启采集帧直出的设置与指定像素画布替身
   * @param pixels 画布将产出的像素字节
   */
  setupEnabledCapture = (pixels: Uint8Array): void => {
    vi.mocked(getSettings).mockResolvedValue({ ...BASE_SETTINGS, frameStreamEnabled: true });
    vi.mocked(toCanvas).mockResolvedValue(buildCanvasStub(pixels));
  },
  /**
   * 渲染组件并等待离屏 FloatingPanel 挂载可见
   */
  renderAndFindPanel = async (): Promise<void> => {
    render(<FrameEmitter />);
    await screen.findByTestId(PANEL_TEST_ID);
  },
  /**
   * 断言推送次数达到期望值
   * @param expectedCalls 期望调用次数
   */
  expectPushTimes = (expectedCalls: number): void => {
    expect(pushCaptureFrame).toHaveBeenCalledTimes(expectedCalls);
  },
  /**
   * 断言最近一次推送的画布尺寸与像素 Base64 符合预期
   * @param pixels 期望已推送的原始 RGBA 字节
   */
  expectPushPayload = (pixels: Uint8Array): void => {
    expect(pushCaptureFrame).toHaveBeenLastCalledWith(
      CANVAS_PIXEL_WIDTH,
      CANVAS_PIXEL_HEIGHT,
      uint8BytesToBase64(pixels),
    );
  },
  /**
   * 等待推送次数达到期望值
   * @param expectedCalls 期望调用次数
   */
  waitForPushTimes = async (expectedCalls: number): Promise<void> => {
    await waitFor(() => {
      expectPushTimes(expectedCalls);
    }, WAIT_OPTIONS);
  },
  /**
   * 等待推送次数达到期望值并核对最近一次推送负载
   * @param expectedCalls 期望调用次数
   * @param pixels 期望已推送的原始 RGBA 字节
   */
  waitForPushPayload = async (expectedCalls: number, pixels: Uint8Array): Promise<void> => {
    await waitFor(() => {
      expectPushTimes(expectedCalls);
      expectPushPayload(pixels);
    }, WAIT_OPTIONS);
  },
  /**
   * 连续触发两次推送失败并断言第二次错误日志被节流抑制
   */
  verifyFailureThrottled = async (): Promise<void> => {
    vi.mocked(pushCaptureFrame).mockRejectedValueOnce(new Error("第一次模拟失败"));
    await emitTick();
    await waitForPushTimes(CALL_ONCE);
    vi.mocked(pushCaptureFrame).mockRejectedValueOnce(new Error("第二次模拟失败"));
    await emitTick();
    await waitForPushTimes(CALL_TWICE);
    expect(reportDebugLog).toHaveBeenCalledTimes(CALL_ONCE);
  },
  /**
   * 断言 html-to-image 以 340×240、pixelRatio 2、透明覆盖样式调用
   */
  expectToCanvasOptions = (): void => {
    expect(toCanvas).toHaveBeenCalledWith(expect.any(HTMLElement), {
      height: 240,
      pixelRatio: 2,
      skipFonts: true,
      style: {
        height: "240px",
        left: "0px",
        margin: "0px",
        position: "static",
        top: "0px",
        transform: "none",
        width: "340px",
      },
      width: 340,
    });
  };

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(getSettings).mockResolvedValue(BASE_SETTINGS);
  vi.mocked(onCaptureFrameTick).mockImplementation((handler) => {
    tickRef.current = handler;
    return vi.fn();
  });
  vi.mocked(pushCaptureFrame).mockResolvedValue();
});

// #endregion

describe("FrameEmitter 采集帧直出组件", () => {
  it("开关关闭时不渲染离屏面板，节拍到达也不渲染画布或推送像素", async () => {
    const { container } = render(<FrameEmitter />);
    await waitFor(() => {
      expect(getSettings).toHaveBeenCalledTimes(CALL_ONCE);
    }, WAIT_OPTIONS);

    expect(container.firstChild).toBeNull();
    expect(screen.queryByTestId(PANEL_TEST_ID)).toBeNull();
    await emitTick();
    expect(toCanvas).not.toHaveBeenCalled();
    expect(pushCaptureFrame).not.toHaveBeenCalled();
  });

  it("开关开启时挂载离屏 FloatingPanel，按节拍以预期参数渲染并推送像素", async () => {
    const initialPixels = buildPixels(ZERO);
    setupEnabledCapture(initialPixels);
    await renderAndFindPanel();

    await emitTick();
    await waitForPushPayload(CALL_ONCE, initialPixels);
    expectToCanvasOptions();
  });

  it("像素哈希未变化时重复节拍跳发，像素变化后触发再次推送", async () => {
    const initialPixels = buildPixels(ZERO), updatedPixels = buildPixels(ONE);
    setupEnabledCapture(initialPixels);
    await renderAndFindPanel();

    await emitTick();
    await waitForPushTimes(CALL_ONCE);
    await emitTick();
    expectPushTimes(CALL_ONCE);

    vi.mocked(toCanvas).mockResolvedValue(buildCanvasStub(updatedPixels));
    await emitTick();
    await waitForPushPayload(CALL_TWICE, updatedPixels);
  });

  it("推送失败时不更新哈希基准且节流错误日志，恢复后同一帧可重试成功", async () => {
    const pixels = buildPixels(ONE);
    setupEnabledCapture(pixels);
    await renderAndFindPanel();
    await verifyFailureThrottled();

    vi.mocked(pushCaptureFrame).mockResolvedValueOnce();
    await emitTick();
    await waitForPushPayload(CALL_THREE, pixels);
  });
});
