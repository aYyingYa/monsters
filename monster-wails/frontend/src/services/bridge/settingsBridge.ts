import type {
  AppSettings,
  TimerFormSnapshot,
  WindowModeInfo,
  WindowPosition,
} from "../../types/settings";
import type { RecordResult, TimerState } from "../../types/App";
import { getBindings } from "./bindings";

// #region 设置、窗口模式与快照桥接

/**
 * 读取当前设置
 * @returns 应用设置
 */
export const getSettings = (): Promise<AppSettings> => getBindings().GetSettings(),
  /**
   * 校验并保存设置（随后重注册全局快捷键）
   * @param settings 目标设置
   * @returns 校验后的设置
   */
  saveSettings = (settings: AppSettings): Promise<AppSettings> => getBindings().SaveSettings(settings),
  /**
   * 读取窗口模式（启动时确定渲染形态）
   * @returns 窗口模式信息
   */
  getWindowMode = (): Promise<WindowModeInfo> => getBindings().GetWindowMode(),
  /**
   * 开启或关闭独立浮窗子窗口（无需重启主程序）
   * @param enabled 是否开启
   * @returns 结果提示文案
   */
  setFloatingMode = (enabled: boolean): Promise<string> => getBindings().SetFloatingMode(enabled),
  /**
   * 设置是否启用应用帧直出（主进程前端渲染透明 RGBA 帧写共享内存供外部工具采集，不创建任何窗口）
   * @param enabled 是否开启
   * @returns 更新后的应用设置
   */
  setFrameStreamEnabled = (enabled: boolean): Promise<AppSettings> =>
    getBindings().SetFrameStreamEnabled(enabled),
  /**
   * 推送一帧非预乘 RGBA8 像素到主进程写入共享内存（预乘由 Go 侧完成）
   * @param width 帧宽度（像素）
   * @param height 帧高度（像素）
   * @param rgbaBase64 非预乘 RGBA8 像素字节的 Base64 编码
   */
  pushCaptureFrame = (width: number, height: number, rgbaBase64: string): Promise<void> =>
    getBindings().PushCaptureFrame(width, height, rgbaBase64),
  /**
   * 设置浮窗鼠标穿透
   * @param enabled 是否开启穿透
   * @returns 更新后的应用设置
   */
  setFloatingClickThrough = (enabled: boolean): Promise<AppSettings> =>
    getBindings().SetFloatingClickThrough(enabled),
  /**
   * 隐藏主窗口至系统托盘
   * @param remember 是否记住「隐藏至托盘」选择
   */
  hideMainWindow = (remember: boolean): Promise<void> => getBindings().HideMainWindow(remember),
  /**
   * 确认直接退出应用
   * @param remember 是否记住「直接关闭」选择
   */
  confirmQuit = (remember: boolean): Promise<void> => getBindings().ConfirmQuit(remember),
  /**
   * 重置浮窗位置为屏幕居中
   */
  resetFloatingPosition = (): Promise<void> => getBindings().ResetFloatingPosition(),
  /**
   * 获取当前窗口左上角坐标
   * @returns 窗口坐标
   */
  getWindowPosition = (): Promise<WindowPosition> => getBindings().GetWindowPosition(),
  /**
   * 实时移动当前窗口（拖动中调用）
   * @param posX 目标横坐标
   * @param posY 目标纵坐标
   */
  setWindowPosition = (posX: number, posY: number): Promise<void> =>
    getBindings().SetWindowPosition(posX, posY),
  /**
   * 持久化浮窗位置（拖动结束时调用）
   * @param posX 目标横坐标
   * @param posY 目标纵坐标
   */
  updateFloatingPosition = (posX: number, posY: number): Promise<void> =>
    getBindings().UpdateFloatingPosition(posX, posY),
  /**
   * 同步计时表单快照（快捷键/浮窗的数据源；null 表示无效）
   * @param snapshot 表单值或 null
   */
  setTimerFormSnapshot = (snapshot: TimerFormSnapshot): Promise<void> =>
    getBindings().SetTimerFormSnapshot(snapshot),
  /**
   * 同步当前选中的游戏日期（快捷键结束记录落库到该日期）
   * @param date 目标日期
   */
  setActiveDate = (date: string): Promise<void> =>
    getBindings().SetActiveDate(date),
  /**
   * 读取当前表单快照（浮窗展示名称与数量）
   * @returns 表单快照或 null
   */
  getFormSnapshot = (): Promise<TimerFormSnapshot> => getBindings().GetFormSnapshot(),
  /**
   * 快照驱动开始计时（浮窗面板调用）
   * @returns 计时器状态
   */
  timerStartBySnapshot = (): Promise<TimerState> => getBindings().TimerStartBySnapshot(),
  /**
   * 快照驱动结束并记录（浮窗面板调用）
   * @returns 记录结果
   */
  timerStopBySnapshot = (): Promise<RecordResult> => getBindings().TimerStopBySnapshot();

// #endregion
