import type { MonsterFormValues } from "./App";

// #region 设置与窗口模式类型（与 Go internal/types 对应）

/** 全局快捷键动作标识 */
export type HotkeyAction =
  | "timerStart"
  | "timerPauseResume"
  | "timerStop"
  | "timerReset"
  | "toggleWorld"
  | "toggleMainWindow";

/** 主窗口关闭按钮行为（tray=隐藏至托盘，quit=直接退出） */
export type CloseAction = "tray" | "quit";

/** 应用设置 */
export interface AppSettings {
  /**
   * 动作到快捷键的映射（空串表示未绑定）
   */
  hotkeys: Partial<Record<HotkeyAction, string>>;
  /**
   * 快捷键操作时系统通知
   */
  notifyOnHotkey: boolean;
  /**
   * 计时结束时系统通知
   */
  notifyOnTimerEnd: boolean;
  /**
   * 达到数量上限时系统通知
   */
  notifyOnLimitReached: boolean;
  /**
   * 系统通知横幅自动收起时长（毫秒，Windows 生效）
   */
  notifyDurationMs: number;
  /**
   * 主窗口关闭按钮行为（tray=隐藏至托盘，quit=直接退出）
   */
  closeAction: CloseAction;
  /**
   * 是否记住关闭按钮行为（false 时每次点击关闭按钮弹窗询问）
   */
  rememberCloseAction: boolean;
  /**
   * 启动应用时自动检查更新
   */
  autoCheckUpdate: boolean;
  /**
   * 启动自动检查时忽略的版本标签（如 v1.3.0）
   */
  ignoredUpdateVersion: string;
  /**
   * 浮窗模式（独立无边框置顶子窗口）
   */
  floatingMode: boolean;
  /**
   * 浮窗鼠标穿透（开启后浮窗不拦截鼠标事件）
   */
  floatingClickThrough: boolean;
  /**
   * 是否生成采集专用离屏镜像窗口（供 GameCast 等 WGC 工具句柄采集，人眼不可见）
   */
  floatingCaptureMirror: boolean;
  /**
   * 采集镜像是否使用纯绿 #00FF00 键色底（可选字段，缺省按 false 处理）
   */
  floatingCaptureMirrorGreenScreen?: boolean;
}

/** 窗口左上角坐标（屏幕坐标） */
export interface WindowPosition {
  /**
   * 横坐标
   */
  x: number;
  /**
   * 纵坐标
   */
  y: number;
}

/** 窗口模式信息（启动时确定渲染形态） */
export interface WindowModeInfo {
  /**
   * 是否浮窗模式
   */
  floating: boolean;
  /**
   * 是否为采集专用离屏镜像窗口（渲染浮窗组件但叠加纯色面板底）
   */
  captureMirror?: boolean;
  /**
   * 采集镜像当前是否使用纯绿 #00FF00 键色底（可选字段，缺省按 false 处理）
   */
  captureMirrorGreenScreen?: boolean;
  /**
   * 应用版本号
   */
  version: string;
}

/** 计时表单快照（null 表示未同步/无效） */
export type TimerFormSnapshot = MonsterFormValues | null;

// #endregion
