import {
  EVENT_CAPTURE_MIRROR_GREEN_SCREEN,
  EVENT_CLOSE_REQUESTED,
  EVENT_UPDATE_AVAILABLE,
  EVENT_UPDATE_PROGRESS,
  EVENT_WORLD_TOGGLED,
} from "../../configs";
import type { UpdateInfo } from "../../types/App";

// #region Wails 运行时事件与外链桥接（类型安全封装，避免引入含 any 的 wailsjs 声明）

declare global {
  interface Window {
    /** Wails 注入的原生运行时接口（纯浏览器环境不存在） */
    runtime?: {
      /**
       * 订阅指定事件
       * @param eventName 事件名
       * @param callback 事件回调
       * @returns 取消订阅函数
       */
      EventsOn: (eventName: string, callback: (...data: unknown[]) => void) => () => void;
      /**
       * 使用系统默认浏览器打开外部链接
       * @param url 目标链接
       */
      BrowserOpenURL?: (url: string) => void;
    };
  }
}

const
  /** 事件首个载荷下标 */
  FIRST_PAYLOAD_INDEX = 0,
  /** 空清理函数（纯浏览器环境无运行时事件时使用） */
  noopUnsubscribe = (): void => {
    // 无需清理
  },
  /**
   * 订阅指定 Wails 事件
   * @param eventName 事件名
   * @param handler 事件回调
   * @returns 取消订阅函数
   */
  subscribeEvent = <T>(eventName: string, handler: (payload: T) => void): (() => void) => {
    const eventsOn = window.runtime?.EventsOn;
    if (!eventsOn) {
      return noopUnsubscribe;
    }
    return eventsOn(eventName, (...data: unknown[]) => {
      handler(data[FIRST_PAYLOAD_INDEX] as T);
    });
  },
  /**
   * 订阅主窗口关闭确认请求事件
   * @param handler 收到关闭请求时的回调
   * @returns 取消订阅函数
   */
  onCloseRequested = (handler: () => void): (() => void) =>
    subscribeEvent<undefined>(EVENT_CLOSE_REQUESTED, () => {
      handler();
    }),
  /**
   * 订阅启动自动检查发现新版本事件
   * @param handler 发现新版本时的回调
   * @returns 取消订阅函数
   */
  onUpdateAvailable = (handler: (info: UpdateInfo) => void): (() => void) =>
    subscribeEvent<UpdateInfo>(EVENT_UPDATE_AVAILABLE, handler),
  /**
   * 订阅更新包下载进度事件
   * @param handler 进度回调（0~100）
   * @returns 取消订阅函数
   */
  onUpdateProgress = (handler: (percent: number) => void): (() => void) =>
    subscribeEvent<number>(EVENT_UPDATE_PROGRESS, handler),
  /**
   * 订阅快捷键切换是否在本世界事件
   * @param handler 回调最新是否在本世界状态
   * @returns 取消订阅函数
   */
  onWorldToggled = (handler: (isInWorld: boolean) => void): (() => void) =>
    subscribeEvent<boolean>(EVENT_WORLD_TOGGLED, handler),
  /**
   * 订阅采集镜像绿幕底色开关变化事件
   * @param handler 回调最新是否开启绿幕底色
   * @returns 取消订阅函数
   */
  onCaptureMirrorGreenScreen = (handler: (enabled: boolean) => void): (() => void) =>
    subscribeEvent<boolean>(EVENT_CAPTURE_MIRROR_GREEN_SCREEN, handler),
  /**
   * 使用系统默认浏览器打开 Gitee Release 下载页（校验域名防任意协议跳转）
   * @param url 目标链接
   */
  openExternalURL = (url: string): void => {
    if (!/^https:\/\/gitee\.com\//u.test(url)) {
      return;
    }
    if (window.runtime?.BrowserOpenURL) {
      window.runtime.BrowserOpenURL(url);
      return;
    }
    window.open(url, "_blank", "noopener,noreferrer");
  };

export {
  onCaptureMirrorGreenScreen,
  onCloseRequested,
  onUpdateAvailable,
  onUpdateProgress,
  onWorldToggled,
  openExternalURL,
};
// #endregion
