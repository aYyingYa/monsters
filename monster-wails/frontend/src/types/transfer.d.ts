import type { AccountRecord, HistoryState, Monster } from "./App";

// #region 数据导入导出类型（与 Go internal/types 对应）

/** 锄地导出数据体 */
export interface ChudiTransferData {
  /**
   * 日期索引（YYYY-MM-DD）
   */
  dates: string[];
  /**
   * 日期到怪物记录的映射
   */
  files: Record<string, Monster[]>;
  /**
   * 名称历史与级联默认值
   */
  history: HistoryState;
}

/** 呱唧地导出数据体 */
export interface GuajidiTransferData {
  /**
   * 账号记录数组
   */
  accounts: AccountRecord[];
}

/** 锄地导入预览（Go 侧解析校验后返回） */
export interface ChudiImportPreview {
  /**
   * 用户取消文件选择
   */
  canceled: boolean;
  /**
   * 校验后的导入数据（确认后原样回传 ApplyChudiImport）
   */
  data: ChudiTransferData;
  /**
   * 数据概况文案
   */
  summary: string;
}

/** 呱唧地导入预览（Go 侧解析校验后返回） */
export interface GuajidiImportPreview {
  /**
   * 用户取消文件选择
   */
  canceled: boolean;
  /**
   * 校验后的导入数据（确认后原样回传 ApplyGuajidiImport）
   */
  data: GuajidiTransferData;
  /**
   * 数据概况文案
   */
  summary: string;
}

// #endregion
