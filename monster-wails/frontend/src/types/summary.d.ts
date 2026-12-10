import type { MonsterType } from "../configs";
import type { HistoryState, Monster } from "./monster";

// #region 统计卡片

/**
 * 单张统计卡片的完整展示数据（与 Go types.CountCardData 对应）
 */
export interface CountCardData {
  /**
   * 卡片标题（怪物类型）
   */
  title: string;
  /**
   * 当前累计数量
   */
  count: number;
  /**
   * 数量上限
   */
  limit: number;
  /**
   * 进度文本（如 62/400，点击复制）
   */
  progressText: string;
  /**
   * 表单是否命中本卡片（类型匹配且名称非空且数量 > 0）
   */
  active: boolean;
  /**
   * 剩余数量文案
   */
  remainingText: string;
  /**
   * 车数预估文案（未命中时为空串）
   */
  carText: string;
  /**
   * 上限预警文案（已上限 / 下一车上限；未命中或余量充足时为空串）
   */
  limitWarningText: string;
  /**
   * 本世界已有的该类型怪物名称列表
   */
  inWorldNames: string[];
  /**
   * 「本世界已无」完整文案
   */
  notInWorldText: string;
}

/**
 * 统计摘要（与 Go types.SummaryResult 对应）
 */
export interface SummaryResult {
  /**
   * 精英怪卡片
   */
  elite: CountCardData;
  /**
   * 小怪卡片
   */
  default: CountCardData;
}

/**
 * 统计摘要的表单查询条件（与 Go types.SummaryFormQuery 对应）
 */
export interface SummaryFormQuery {
  /**
   * 表单怪物类型
   */
  formType: MonsterType;
  /**
   * 表单怪物名称
   */
  formName: string;
  /**
   * 表单怪物数量
   */
  formCount: number;
}

// #endregion

// #region 计时器与记录结果

/**
 * 计时器运行模式
 */
export type TimerMode = "idle" | "paused" | "running";

/**
 * 计时器状态快照（与 Go types.TimerState 对应）
 */
export interface TimerState {
  /**
   * 当前模式
   */
  mode: TimerMode;
  /**
   * 快照时刻的已运行毫秒数
   */
  elapsedMs: number;
  /**
   * 快照生成时刻（Unix 毫秒），前端据此插值显示
   */
  snapshotAt: number;
}

/**
 * 新增/更新怪物记录后的返回（与 Go types.RecordResult 对应）
 */
export interface RecordResult {
  /**
   * 落库后的记录
   */
  monster: Monster;
  /**
   * 最新历史状态
   */
  history: HistoryState;
  /**
   * 操作成功提示文案
   */
  message: string;
}

// #endregion
