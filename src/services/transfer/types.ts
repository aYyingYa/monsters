import type { FormDefaults, NameMonsterMap } from "../monsterHistoryService";
import type { AccountRecord, Monster } from "../../types/App";
import type { TransferKind } from "../../configs";

// #region 类型定义

/** 锄地历史导出结构（nameOrder 承载最近使用顺序，跨端导入时按序重建映射键序） */
export interface TransferHistory {
  /** 名称到怪物属性的映射 */
  nameMonsterMap: NameMonsterMap;
  /** 名称键序（最近使用在前） */
  nameOrder: string[];
  /** 表单级联默认值 */
  formDefaults: FormDefaults;
}

/** 锄地导出数据体 */
export interface ChudiTransferData {
  /** 日期索引（YYYY-MM-DD） */
  dates: string[];
  /** 日期到怪物记录的映射 */
  files: Record<string, Monster[]>;
  /** 名称历史与级联默认值 */
  history: TransferHistory;
}

/** 呱唧地导出数据体 */
export interface GuajidiTransferData {
  /** 账号记录数组 */
  accounts: AccountRecord[];
}

/** 导出文件统一信封（两端共用的交换格式） */
export interface TransferBundle<TData> {
  /** 应用标识，固定为 monster */
  app: string;
  /** 数据域类型 */
  kind: TransferKind;
  /** 格式版本 */
  version: number;
  /** 导出时间戳（Unix 毫秒） */
  exportedAt: number;
  /** 数据体 */
  data: TData;
}

// #endregion
