import { renderHook } from "@testing-library/react";
import { toBlob } from "html-to-image";
import { beforeEach, describe, expect, it, vi } from "vitest";
import useScreenshot from "./useScreenshot";
import { SCREENSHOT_PIXEL_RATIO } from "../configs";
import { copyImage } from "../services/wailsBridge";

// #region 类型定义与依赖替身
/** 截图检查状态 */
interface InspectionState {
  clonedDisplay: string;
  passedHeight: number;
  passedPixelRatio: number;
  realInlineDisplay: string;
}

/** 测试目标容器 */
interface BuiltTarget {
  target: HTMLDivElement;
  screenshotOnly: HTMLDivElement;
}

/** 截图执行参数 */
interface CaptureRunOptions {
  capture: (target: HTMLElement | null) => Promise<void>;
  target: BuiltTarget;
  state: InspectionState;
  brandStyle: CSSStyleDeclaration;
}

vi.mock("html-to-image", () => ({
  toBlob: vi.fn(),
}));
vi.mock("../services/wailsBridge", () => ({
  copyImage: vi.fn(),
}));

/** 模拟浏览器原生 CSSStyleDeclaration 的品牌校验行为 */
class BrandCheckedStyle {
  /** 模拟浏览器原生对象内部槽位（Proxy 不在集合内，读取原生 getter 时抛 Illegal invocation） */
  private static readonly slots = new WeakSet<object>();

  private readonly serializedCssText: string;
  private readonly fallbackDisplay: string;

  /**
   * @param cssText 序列化样式文本
   * @param fallbackDisplay getPropertyValue 回退 display 值
   */
  constructor(cssText: string, fallbackDisplay: string) {
    BrandCheckedStyle.slots.add(this);
    this.serializedCssText = cssText;
    this.fallbackDisplay = fallbackDisplay;
  }

  /**
   * 序列化样式文本（原生 getter，要求 this 为真实实例）
   * @returns 序列化样式文本
   */
  get cssText(): string {
    if (!BrandCheckedStyle.slots.has(this)) {
      throw new TypeError("Illegal invocation");
    }
    return this.serializedCssText;
  }

  /**
   * 变换原点（原生 getter，要求 this 为真实实例）
   * @returns 变换原点
   */
  get transformOrigin(): string {
    if (!BrandCheckedStyle.slots.has(this)) {
      throw new TypeError("Illegal invocation");
    }
    return "0px 0px";
  }

  /**
   * 读取指定样式属性
   * @param property 属性名
   * @returns 属性值
   */
  getPropertyValue(property: string): string {
    if (property === "display") {
      return this.fallbackDisplay;
    }
    return "";
  }
}

const
  DISPLAY_BLOCK = "block",
  DISPLAY_NONE = "none",
  EMPTY_DISPLAY = "",
  EXPANDED_HEIGHT = 168,
  INVALID_HEIGHT = -1,
  SAMPLE_CSS_TEXT = "color: rgb(1, 2, 3); display: none;",
  CLIPBOARD_ERROR_MESSAGE = "写入系统剪贴板失败",
  /**
   * 构造包含截图专属隐藏节点的目标容器
   * @returns 目标容器与内部隐藏节点
   */
  buildTarget = (): BuiltTarget => {
    const
      target = document.createElement("div"),
      screenshotOnly = document.createElement("div");
    screenshotOnly.setAttribute("data-screenshot-only", "true");
    screenshotOnly.style.display = DISPLAY_NONE;
    screenshotOnly.textContent = "可点菜：太子";
    target.appendChild(screenshotOnly);
    return { screenshotOnly, target };
  },
  /**
   * 模拟 html-to-image 的 cloneCSSStyle 读取逻辑并返回克隆后的 display
   * @param sourceStyle 计算样式
   * @returns 克隆样式中的 display
   */
  readClonedDisplay = (sourceStyle: CSSStyleDeclaration): string => {
    const cloned = document.createElement("div");
    if (sourceStyle.cssText) {
      cloned.style.cssText = sourceStyle.cssText;
      cloned.style.transformOrigin = sourceStyle.transformOrigin;
      return cloned.style.getPropertyValue("display");
    }
    return sourceStyle.getPropertyValue("display");
  },
  /**
   * 设置截图替身并执行截图
   * @param options 截图执行参数
   */
  runCapture = async (options: CaptureRunOptions): Promise<void> => {
    const
      { capture, target, state, brandStyle } = options,
      originalGetComputedStyle = window.getComputedStyle;
    vi.spyOn(target.target, "getBoundingClientRect").mockReturnValue({ height: EXPANDED_HEIGHT } as DOMRect);
    // 注意：jsdom 在 Window.prototype 上将 getComputedStyle 定义为带绑定 setter 的访问器，用 stubGlobal 替换为普通数据属性
    vi.stubGlobal("getComputedStyle", (element: Element, pseudoElt?: string | null): CSSStyleDeclaration => {
      if (element === target.screenshotOnly && !pseudoElt) {
        return brandStyle;
      }
      return originalGetComputedStyle.call(window, element, pseudoElt);
    });
    vi.mocked(toBlob).mockImplementation((_node, blobOptions) => {
      state.passedHeight = blobOptions?.height ?? INVALID_HEIGHT;
      state.passedPixelRatio = blobOptions?.pixelRatio ?? INVALID_HEIGHT;
      state.realInlineDisplay = target.screenshotOnly.style.display;
      state.clonedDisplay = readClonedDisplay(window.getComputedStyle(target.screenshotOnly));
      return Promise.resolve(new Blob(["fake-png"], { type: "image/png" }));
    });
    vi.mocked(copyImage).mockResolvedValue(true);
    await capture(target.target);
  };

beforeEach(() => {
  vi.clearAllMocks();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

// #endregion

describe("useScreenshot", () => {
  it("空 cssText 时走 getPropertyValue 展开克隆节点，真实 DOM 零闪烁且结束后恢复 getComputedStyle", async () => {
    const
      built = buildTarget(),
      { result } = renderHook(() => useScreenshot()),
      state: InspectionState = { clonedDisplay: EMPTY_DISPLAY, passedHeight: INVALID_HEIGHT, passedPixelRatio: INVALID_HEIGHT, realInlineDisplay: EMPTY_DISPLAY };

    await runCapture({
      brandStyle: new BrandCheckedStyle(EMPTY_DISPLAY, DISPLAY_NONE) as unknown as CSSStyleDeclaration,
      capture: result.current.capture,
      state,
      target: built,
    });

    expect(state.passedHeight).toBe(EXPANDED_HEIGHT);
    expect(state.passedPixelRatio).toBe(SCREENSHOT_PIXEL_RATIO);
    expect(state.realInlineDisplay).toBe(DISPLAY_NONE);
    expect(state.clonedDisplay).toBe(DISPLAY_BLOCK);
    expect(window.getComputedStyle(built.screenshotOnly).getPropertyValue("display")).toBe(DISPLAY_NONE);
    expect(built.screenshotOnly.style.display).toBe(DISPLAY_NONE);
  });

  it("非空 cssText（旧版 WebView2 快路径）时将 display: none 改写为 block 且不抛 Illegal invocation", async () => {
    const
      built = buildTarget(),
      { result } = renderHook(() => useScreenshot()),
      state: InspectionState = { clonedDisplay: EMPTY_DISPLAY, passedHeight: INVALID_HEIGHT, passedPixelRatio: INVALID_HEIGHT, realInlineDisplay: EMPTY_DISPLAY };

    await runCapture({
      brandStyle: new BrandCheckedStyle(SAMPLE_CSS_TEXT, DISPLAY_NONE) as unknown as CSSStyleDeclaration,
      capture: result.current.capture,
      state,
      target: built,
    });

    expect(state.clonedDisplay).toBe(DISPLAY_BLOCK);
    expect(state.realInlineDisplay).toBe(DISPLAY_NONE);
    expect(built.screenshotOnly.style.display).toBe(DISPLAY_NONE);
  });

  it("截图生成抛错时恢复 getComputedStyle 并向上抛出原始错误", async () => {
    const
      built = buildTarget(),
      { result } = renderHook(() => useScreenshot()),
      originalGetComputedStyle = window.getComputedStyle;
    vi.spyOn(built.target, "getBoundingClientRect").mockReturnValue({ height: EXPANDED_HEIGHT } as DOMRect);
    vi.mocked(toBlob).mockRejectedValue(new Error("Illegal invocation"));

    await expect(result.current.capture(built.target)).rejects.toThrow("Illegal invocation");
    expect(window.getComputedStyle).toBe(originalGetComputedStyle);
    expect(built.screenshotOnly.style.display).toBe(DISPLAY_NONE);
  });

  it("剪贴板写入返回 false 时抛出明确错误", async () => {
    const
      built = buildTarget(),
      { result } = renderHook(() => useScreenshot());
    vi.spyOn(built.target, "getBoundingClientRect").mockReturnValue({ height: EXPANDED_HEIGHT } as DOMRect);
    vi.mocked(toBlob).mockResolvedValue(new Blob(["fake-png"], { type: "image/png" }));
    vi.mocked(copyImage).mockResolvedValue(false);

    await expect(result.current.capture(built.target)).rejects.toThrow(CLIPBOARD_ERROR_MESSAGE);
  });

  it("克隆时将包含截图专属节点的祖先高度还原为 auto，非祖先节点保持原高度", async () => {
    const
      built = buildTarget(),
      leafNode = document.createElement("div"),
      { result } = renderHook(() => useScreenshot()),
      originalGetComputedStyle = window.getComputedStyle,
      sampledValues: string[] = [];
    leafNode.style.height = "56px";
    built.target.appendChild(leafNode);
    vi.spyOn(built.target, "getBoundingClientRect").mockReturnValue({ height: EXPANDED_HEIGHT } as DOMRect);
    vi.stubGlobal("getComputedStyle", (element: Element, pseudoElt?: string | null): CSSStyleDeclaration => {
      if (element === built.screenshotOnly && !pseudoElt) {
        return new BrandCheckedStyle(EMPTY_DISPLAY, DISPLAY_NONE) as unknown as CSSStyleDeclaration;
      }
      return originalGetComputedStyle.call(window, element, pseudoElt);
    });
    vi.mocked(toBlob).mockImplementation(() => {
      const ancestorStyle = window.getComputedStyle(built.target);
      sampledValues.push(
        ancestorStyle.height,
        ancestorStyle.getPropertyValue("block-size"),
        window.getComputedStyle(built.screenshotOnly).display,
        window.getComputedStyle(leafNode).height,
      );
      return Promise.resolve(new Blob(["fake-png"], { type: "image/png" }));
    });
    vi.mocked(copyImage).mockResolvedValue(true);

    await result.current.capture(built.target);

    expect(sampledValues).toEqual(["auto", "auto", DISPLAY_BLOCK, "56px"]);
  });

  it("克隆时跳过空的 table 清除浮动伪元素，保留有内容的伪元素", async () => {
    const
      built = buildTarget(),
      { result } = renderHook(() => useScreenshot()),
      originalGetComputedStyle = window.getComputedStyle,
      pseudoContents: string[] = [],
      buildPseudoStyle = (content: string, display: string): CSSStyleDeclaration => ({
        content,
        display,
        getPropertyValue: (property: string): string => {
          if (property === "content") {
            return content;
          }
          return display;
        },
      }) as unknown as CSSStyleDeclaration;
    vi.spyOn(built.target, "getBoundingClientRect").mockReturnValue({ height: EXPANDED_HEIGHT } as DOMRect);
    vi.stubGlobal("getComputedStyle", (element: Element, pseudoElt?: string | null): CSSStyleDeclaration => {
      if (pseudoElt === "::before") {
        return buildPseudoStyle('""', "table");
      }
      if (pseudoElt === "::after") {
        return buildPseudoStyle('"★"', "block");
      }
      return originalGetComputedStyle.call(window, element, pseudoElt);
    });
    vi.mocked(toBlob).mockImplementation(() => {
      pseudoContents.push(
        window.getComputedStyle(built.target, "::before").getPropertyValue("content"),
        window.getComputedStyle(built.target, "::after").getPropertyValue("content"),
      );
      return Promise.resolve(new Blob(["fake-png"], { type: "image/png" }));
    });
    vi.mocked(copyImage).mockResolvedValue(true);

    await result.current.capture(built.target);

    expect(pseudoContents).toEqual(["none", '"★"']);
  });
});
