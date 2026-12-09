import { getBindings } from "./bindings";
import type { SummaryFormQuery, SummaryResult, TimerState } from "../../types/App";

// #region 统计摘要、计时器与剪贴板

/**
 * 构建两张统计卡片的全部展示数据
 * @param date 当前日期
 * @param query 表单查询条件（类型/名称/数量）
 * @returns 统计摘要
 */
export const getSummary = (date: string, query: SummaryFormQuery): Promise<SummaryResult> =>
  getBindings().GetSummary(date, query),
  /**
   * 开始计时
   * @returns 计时器状态快照
   */
  timerStart = (): Promise<TimerState> => getBindings().TimerStart(),
  /**
   * 暂停计时
   * @returns 计时器状态快照
   */
  timerPause = (): Promise<TimerState> => getBindings().TimerPause(),
  /**
   * 继续计时
   * @returns 计时器状态快照
   */
  timerResume = (): Promise<TimerState> => getBindings().TimerResume(),
  /**
   * 停止计时并返回最终用时
   * @returns 计时器状态快照
   */
  timerStop = (): Promise<TimerState> => getBindings().TimerStop(),
  /**
   * 重置计时器（取消记录）
   * @returns 计时器状态快照
   */
  timerReset = (): Promise<TimerState> => getBindings().TimerReset(),
  /**
   * 获取计时器当前状态快照
   * @returns 计时器状态快照
   */
  timerGetState = (): Promise<TimerState> => getBindings().TimerGetState(),
  /**
   * 复制文本到系统剪贴板
   * @param text 待复制文本
   * @returns 是否成功
   */
  copyText = (text: string): Promise<boolean> => getBindings().CopyText(text),
  /**
   * 复制 PNG 图片（Base64）到系统剪贴板
   * @param pngBase64 PNG 图片 Base64
   * @returns 是否成功
   */
  copyImage = (pngBase64: string): Promise<boolean> => getBindings().CopyImage(pngBase64);

// #endregion
