import { toBlob } from "html-to-image";
import { useCallback } from "react";
import {
  SCREENSHOT_BACKGROUND_COLOR,
  SCREENSHOT_PIXEL_RATIO,
  ZERO,
} from "../configs";
import { copyImage } from "../services/wailsBridge";

// #region 类型定义

/**
 * 截图 Hook 返回结果
 */
interface UseScreenshotResult {
  /**
   * 对目标节点截图并写入系统剪贴板（经 Go 侧写剪贴板），失败时抛出具体错误
   * @param target 截图目标 DOM 节点
   */
  capture: (target: HTMLElement | null) => Promise<void>;
}

/** 克隆计算样式覆写规则 */
interface StyleOverrides {
  content?: string;
  display?: string;
  height?: string;
}
// #endregion

// #region 私有函数与 Hook
const
  /** DataURL 中 Base64 内容所在下标 */
  DATA_URL_BASE64_INDEX = 1,
  /** 截图专属节点属性选择器 */
  SCREENSHOT_ONLY_SELECTOR = "[data-screenshot-only]",
  /** 序列化样式中的 display 声明匹配 */
  DISPLAY_DECLARATION_REGEX = /(?<prefix>^|;\s*)display\s*:[^;]+/gu,
  /** 序列化样式中的 height / block-size 声明匹配 */
  HEIGHT_DECLARATION_REGEX = /(?<prefix>^|;\s*)(?:height|block-size)\s*:[^;]+/gu,
  /** 序列化样式末尾分号与空白匹配 */
  TRAILING_SEPARATOR_REGEX = /;?\s*$/u,
  /** 展开后的 display 值 */
  EXPANDED_DISPLAY = "block",
  /** 自适应尺寸值 */
  AUTO_SIZE = "auto",
  /** 空内容伪元素的 content 取值 */
  EMPTY_CONTENT_VALUES: ReadonlySet<string> = new Set(["", '""', "''"]),
  /** 清除浮动伪元素的 display 值 */
  CLEARFIX_PSEUDO_DISPLAY = "table",
  /** 禁用伪元素克隆的 content 值 */
  DISABLED_CONTENT = "none",
  /**
   * 改写序列化样式中的目标声明，未命中时追加到末尾
   * @param cssText 原始序列化样式文本
   * @param pattern 属性匹配正则（含 prefix 命名捕获组）
   * @param declaration 目标声明（如 "display: block"）
   * @returns 改写后的序列化样式文本
   */
  rewriteCssDeclaration = (cssText: string, pattern: RegExp, declaration: string): string => {
    if (!cssText) {
      return cssText;
    }
    const nextCssText = cssText.replace(pattern, `$<prefix>${declaration}`);
    if (nextCssText !== cssText) {
      return nextCssText;
    }
    return `${cssText.replace(TRAILING_SEPARATOR_REGEX, ";")} ${declaration};`;
  },
  /** 判断节点是否应保留在截图中（排除带 data-screenshot-exclude 的节点） */
  includeNodeInScreenshot = (node: Node): boolean => {
    if (node instanceof HTMLElement) {
      return !node.dataset.screenshotExclude;
    }
    return true;
  },
  /** 判断节点是否为截图专属展开节点 */
  isScreenshotOnlyElement = (node: Element): node is HTMLElement =>
    node instanceof HTMLElement && node.dataset.screenshotOnly === "true",
  /** 判断节点是否包含截图专属子节点（隐藏可点菜时这些祖先的已解析高度偏小，克隆时需还原 auto） */
  needsAutoHeight = (element: Element): boolean =>
    element instanceof HTMLElement && element.querySelector(SCREENSHOT_ONLY_SELECTOR) !== null,
  /** 判断是否为无视觉内容的 table 清除浮动伪元素（避免 WebKit SVG 渲染出黑色条带） */
  isEmptyTablePseudo = (style: CSSStyleDeclaration): boolean =>
    style.display === CLEARFIX_PSEUDO_DISPLAY && EMPTY_CONTENT_VALUES.has(style.getPropertyValue("content")),
  /**
   * 读取覆写后的样式属性值
   * @param target 原始计算样式
   * @param property 属性名
   * @param overrides 覆写规则
   * @returns 属性值
   */
  readOverriddenProperty = (target: CSSStyleDeclaration, property: string, overrides: StyleOverrides): string => {
    if (property === "display" && typeof overrides.display === "string") {
      return overrides.display;
    }
    if (property === "content" && typeof overrides.content === "string") {
      return overrides.content;
    }
    if ((property === "height" || property === "block-size" || property === "blockSize") && typeof overrides.height === "string") {
      return overrides.height;
    }
    return target.getPropertyValue(property);
  },
  /** 读取覆写后的序列化样式文本（兼容旧版 WebView2 直接拷贝 cssText 的快路径） */
  readOverriddenCssText = (target: CSSStyleDeclaration, overrides: StyleOverrides): string => {
    if (typeof overrides.height === "string") {
      return rewriteCssDeclaration(target.cssText, HEIGHT_DECLARATION_REGEX, "height: auto");
    }
    if (typeof overrides.display === "string") {
      return rewriteCssDeclaration(target.cssText, DISPLAY_DECLARATION_REGEX, "display: block");
    }
    return target.cssText;
  },
  /**
   * 构造克隆样式代理：按规则覆写属性，原生 getter 固定以真实 CSSStyleDeclaration 为 this
   * @param nativeStyle 原始计算样式
   * @param overrides 覆写规则
   * @returns 代理后的计算样式
   */
  createStyleProxy = (nativeStyle: CSSStyleDeclaration, overrides: StyleOverrides): CSSStyleDeclaration =>
    new Proxy(nativeStyle, {
      get(target, prop) {
        if ((prop === "display" && typeof overrides.display === "string")
          || (prop === "content" && typeof overrides.content === "string")
          || ((prop === "height" || prop === "blockSize") && typeof overrides.height === "string")) {
          return readOverriddenProperty(target, prop, overrides);
        }
        if (prop === "cssText") {
          return readOverriddenCssText(target, overrides);
        }
        if (prop === "getPropertyValue") {
          return (property: string): string => readOverriddenProperty(target, property, overrides);
        }
        // 原生样式 getter 若传入 Proxy 作为 this 会抛 Illegal invocation，必须绑定真实实例
        const value = Reflect.get(target, prop, target);
        if (typeof value === "function") {
          return value.bind(target);
        }
        return value;
      },
    }),
  /**
   * 临时展开隐藏节点并执行同步测量（同一同步代码块内恢复，不经过浏览器绘制帧，页面零闪烁）
   * @param hiddenNodes 截图专属隐藏节点
   * @param measure 同步测量函数
   * @returns 测量结果
   */
  withTemporarilyExpanded = <T>(hiddenNodes: HTMLElement[], measure: () => T): T => {
    const previousDisplays = hiddenNodes.map((node) => node.style.display);
    hiddenNodes.forEach((node) => {
      node.style.display = EXPANDED_DISPLAY;
    });
    try {
      return measure();
    } finally {
      hiddenNodes.forEach((node, index) => {
        node.style.display = previousDisplays[index] ?? "";
      });
    }
  },
  /** 量取展开截图专属节点后的真实高度 */
  measureExpandedHeight = (target: HTMLElement): number => {
    const hiddenNodes = Array.from(target.querySelectorAll<HTMLElement>(SCREENSHOT_ONLY_SELECTOR));
    if (hiddenNodes.length === ZERO) {
      return target.getBoundingClientRect().height;
    }
    return withTemporarilyExpanded(hiddenNodes, () => target.getBoundingClientRect().height);
  },
  /**
   * 解析克隆时的计算样式：展开截图专属节点、还原其祖先高度、跳过空清除浮动伪元素
   * @param originalGetComputedStyle 原始 getComputedStyle
   * @param element 目标元素
   * @param pseudoElt 伪元素选择器
   * @returns 处理后的计算样式
   */
  resolveClonedStyle = (
    originalGetComputedStyle: typeof window.getComputedStyle,
    element: Element,
    pseudoElt?: string | null,
  ): CSSStyleDeclaration => {
    const nativeStyle = originalGetComputedStyle.call(window, element, pseudoElt);
    if (pseudoElt) {
      if (isEmptyTablePseudo(nativeStyle)) {
        return createStyleProxy(nativeStyle, { content: DISABLED_CONTENT });
      }
      return nativeStyle;
    }
    if (isScreenshotOnlyElement(element)) {
      return createStyleProxy(nativeStyle, { display: EXPANDED_DISPLAY });
    }
    if (needsAutoHeight(element)) {
      return createStyleProxy(nativeStyle, { height: AUTO_SIZE });
    }
    return nativeStyle;
  },
  /** 安装截图克隆样式代理，返回同步恢复函数 */
  installExpandedComputedStyle = (): (() => void) => {
    const originalGetComputedStyle = window.getComputedStyle;
    window.getComputedStyle = (element: Element, pseudoElt?: string | null): CSSStyleDeclaration =>
      resolveClonedStyle(originalGetComputedStyle, element, pseudoElt);
    return (): void => {
      window.getComputedStyle = originalGetComputedStyle;
    };
  },
  /**
   * 在克隆样式代理下执行截图并确保恢复原始 getComputedStyle
   * @param target 截图目标节点
   * @param expandedHeight 展开截图专属节点后的高度
   * @returns 截图 Blob（生成失败时为 null）
   */
  captureBlob = async (target: HTMLElement, expandedHeight: number): Promise<Blob | null> => {
    const restoreComputedStyle = installExpandedComputedStyle();
    try {
      return await toBlob(target, {
        backgroundColor: SCREENSHOT_BACKGROUND_COLOR,
        filter: includeNodeInScreenshot,
        height: expandedHeight,
        pixelRatio: SCREENSHOT_PIXEL_RATIO,
      });
    } finally {
      restoreComputedStyle();
    }
  },
  /** 将 Blob 转为 Base64（不含 dataURL 前缀） */
  blobToBase64 = (blob: Blob): Promise<string> =>
    new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = (): void => {
        const dataUrl = String(reader.result),
          base64 = dataUrl.split(",")[DATA_URL_BASE64_INDEX] ?? "";
        resolve(base64);
      };
      reader.onerror = (): void => {
        reject(new Error("图片编码失败"));
      };
      reader.readAsDataURL(blob);
    }),
  /** 校验截图 Blob 非空 */
  ensureBlob = (blob: Blob | null): Blob => {
    if (!blob) {
      throw new Error("截图图片生成失败");
    }
    return blob;
  },
  /** 截图 Hook */
  useScreenshot = (): UseScreenshotResult => {
    const capture = useCallback(
      async (target: HTMLElement | null): Promise<void> => {
        if (!target) {
          throw new Error("截图目标不存在");
        }
        const
          expandedHeight = measureExpandedHeight(target),
          blob = ensureBlob(await captureBlob(target, expandedHeight)),
          copied = await copyImage(await blobToBase64(blob));
        if (!copied) {
          throw new Error("写入系统剪贴板失败");
        }
      },
      [],
    );

    return { capture };
  };
// #endregion

export default useScreenshot;
export type { UseScreenshotResult };
