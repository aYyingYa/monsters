// #region 错误文案提取

/**
 * 提取错误展示文案（Wails 桥接错误为 Error 实例，消息来自 Go 侧）
 * @param error 捕获的错误
 * @returns 展示文案
 */
export const toErrorMessage = (error: unknown): string => {
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
};

// #endregion
