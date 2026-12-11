import { EVENT_CLOSE_REQUESTED } from "../../configs";

// #region Wails 运行时事件桥接（类型安全封装，避免引入含 any 的 wailsjs 声明）

declare global {
  interface Window {
    /** Wails 注入的原生运行时事件接口（纯浏览器环境不存在） */
    runtime?: {
      /**
       * 订阅指定事件
       * @param eventName 事件名
       * @param callback 事件回调
       * @returns 取消订阅函数
       */
      EventsOn: (eventName: string, callback: (...data: unknown[]) => void) => () => void;
    };
  }
}

/**
 * 订阅主窗口关闭确认请求事件
 * @param handler 收到关闭请求时的回调
 * @returns 取消订阅函数（运行时未注入时返回空函数）
 */
export const onCloseRequested = (handler: () => void): (() => void) => {
  const eventsOn = window.runtime?.EventsOn;
  if (!eventsOn) {
    return (): void => {
      // 纯浏览器环境无运行时事件，无需清理
    };
  }
  return eventsOn(EVENT_CLOSE_REQUESTED, () => {
    handler();
  });
};

// #endregion
