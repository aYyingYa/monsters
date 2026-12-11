// #region 前端调试日志（写入程序同目录 monster-debug.log，排查启动黑屏）

/** 早期日志条目（模块加载前由 index.html 内联脚本捕获） */
export interface EarlyDebugLog {
  level: string;
  message: string;
}

declare global {
  interface Window {
    earlyDebugLogs?: EarlyDebugLog[];
  }
}

const
  MAX_BUFFERED_LOGS = 100,
  MAX_MESSAGE_LENGTH = 3000,
  SLICE_START = 0,
  /**
   * 将未知异常序列化为可读文本（含堆栈）
   * @param error 异常对象
   * @returns 格式化后的错误文本
   */
  formatDebugError = (error: unknown): string => {
    if (error instanceof Error) {
      const stack = error.stack ?? "";
      return `${error.name}: ${error.message}\n${stack}`.slice(SLICE_START, MAX_MESSAGE_LENGTH);
    }
    return String(error).slice(SLICE_START, MAX_MESSAGE_LENGTH);
  },
  /**
   * 读取 Wails 前端日志绑定（未注入时返回 null）
   * @returns 上报函数或 null
   */
  resolveReporter = (): ((level: string, message: string) => Promise<void>) | null => {
    const reporter = window.go?.main?.App?.ReportFrontendLog;
    if (typeof reporter === "function") {
      return reporter;
    }
    return null;
  },
  /**
   * 上报一条调试日志到 Go 侧；桥接未就绪时暂存到 window.earlyDebugLogs，就绪后补发
   * @param level 日志级别（INFO / ERROR / WARN / BOOT）
   * @param message 日志内容
   */
  reportDebugLog = (level: string, message: string): void => {
    const
      reporter = resolveReporter(),
      buffer = window.earlyDebugLogs ?? [];
    if (reporter !== null) {
      reporter(level, message).catch((): void => {
        // 上报失败不影响页面运行
      });
      return;
    }
    if (buffer.length < MAX_BUFFERED_LOGS) {
      buffer.push({ level, message });
      window.earlyDebugLogs = buffer;
    }
  },
  /**
   * 补发模块加载前缓存的早期日志
   */
  flushEarlyDebugLogs = (): void => {
    const buffered = window.earlyDebugLogs ?? [];
    window.earlyDebugLogs = [];
    for (const entry of buffered) {
      reportDebugLog(entry.level, entry.message);
    }
  },
  /**
   * 安装全局错误捕获（未处理 Promise 拒绝、console.error 转发），并补发早期脚本错误
   */
  installGlobalErrorHooks = (): void => {
    window.addEventListener("unhandledrejection", (event: PromiseRejectionEvent) => {
      reportDebugLog("unhandledrejection", formatDebugError(event.reason));
    });
    const
      consoleRef = globalThis.console,
      originalConsoleError = consoleRef.error.bind(consoleRef);
    consoleRef.error = (...args: unknown[]): void => {
      originalConsoleError(...args);
      reportDebugLog("console.error", args.map(formatDebugError).join(" "));
    };
    flushEarlyDebugLogs();
    reportDebugLog("BOOT", "前端入口 main.tsx 已执行，全局错误钩子已安装");
  };

// #endregion

export { formatDebugError, installGlobalErrorHooks, reportDebugLog };
