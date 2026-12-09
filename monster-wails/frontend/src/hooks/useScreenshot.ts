import { toBlob } from "html-to-image";
import { useCallback } from "react";
import {
  SCREENSHOT_BACKGROUND_COLOR,
  SCREENSHOT_PIXEL_RATIO,
} from "../configs";
import { copyImage } from "../services/wailsBridge";

// #region 类型定义
/**
 * 截图目标节点过滤器
 * @param node DOM 节点
 * @returns 是否保留该节点
 */
type ScreenshotFilter = (node: Node) => boolean;

/**
 * 截图 Hook 返回结果
 */
interface UseScreenshotResult {
  /**
   * 对目标节点截图并写入系统剪切板（经 Go 侧写剪贴板）
   * @param target 截图目标 DOM 节点
   * @returns 是否成功
   */
  capture: (target: HTMLElement | null) => Promise<boolean>;
}
// #endregion

// #region 私有函数与 Hook
const
  /** DataURL 中 Base64 内容所在下标（"data:image/png;base64,<内容>" 逗号后第一段） */
  DATA_URL_BASE64_INDEX = 1,
  /**
   * 判断节点是否应被排除在截图之外
   * @param node DOM 节点
   * @returns true 表示保留，false 表示排除
   */
  includeNodeInScreenshot: ScreenshotFilter = (node) => {
    if (node instanceof HTMLElement) {
      return !node.dataset.screenshotExclude;
    }
    return true;
  },
  /**
   * 将 Blob 转为 Base64（不含 dataURL 前缀）
   * @param blob 图片 Blob
   * @returns Base64 字符串
   */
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
  /**
   * 截图 Hook
   * @returns 截图触发函数
   */
  useScreenshot = (): UseScreenshotResult => {
    const capture = useCallback(
      async (target: HTMLElement | null): Promise<boolean> => {
        if (!target) {
          return false;
        }

        try {
          const blob = await toBlob(target, {
            backgroundColor: SCREENSHOT_BACKGROUND_COLOR,
            filter: includeNodeInScreenshot,
            pixelRatio: SCREENSHOT_PIXEL_RATIO,
          });
          if (!blob) {
            return false;
          }
          // 图片经 Base64 传给 Go 侧写入系统剪贴板
          return await copyImage(await blobToBase64(blob));
        } catch {
          return false;
        }
      },
      [],
    );

    return { capture };
  };
// #endregion

export default useScreenshot;
export type { UseScreenshotResult };
