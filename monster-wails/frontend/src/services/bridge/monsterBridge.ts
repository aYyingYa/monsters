import { getBindings } from "./bindings";
import type { Monster, MonsterFormValues, RecordResult } from "../../types/App";

// #region 日期与怪物记录

/**
 * 获取当前游戏日期（凌晨 4 点换日）
 * @returns 日期字符串（YYYY-MM-DD）
 */
export const getGameDate = (): Promise<string> => getBindings().GetGameDate(),
  /**
   * 列出全部日期文件（升序）
   * @returns 日期数组
   */
  listDates = (): Promise<string[]> => getBindings().ListDates(),
  /**
   * 确保日期在索引中存在（不存在时创建空记录）
   * @param date 日期
   */
  ensureDate = (date: string): Promise<void> => getBindings().EnsureDate(date),
  /**
   * 读取指定日期的怪物记录
   * @param date 日期
   * @returns 怪物数组
   */
  loadMonsters = (date: string): Promise<Monster[]> => getBindings().LoadMonsters(date),
  /**
   * 结束计时并记录
   * @param date 当前日期
   * @param values 表单值
   * @returns 记录结果（记录 + 最新历史 + 提示文案）
   */
  confirmTimedRecord = (date: string, values: MonsterFormValues): Promise<RecordResult> =>
    getBindings().ConfirmTimedRecord(date, values),
  /**
   * 不计用时直接插入记录
   * @param date 当前日期
   * @param values 表单值
   * @returns 记录结果
   */
  insertNoTimeRecord = (date: string, values: MonsterFormValues): Promise<RecordResult> =>
    getBindings().InsertNoTimeRecord(date, values),
  /**
   * 更新既有怪物记录
   * @param date 当前日期
   * @param id 记录id
   * @param values 表单值
   * @returns 记录结果
   */
  updateMonster = (date: string, id: string, values: MonsterFormValues): Promise<RecordResult> =>
    getBindings().UpdateMonster(date, id, values),
  /**
   * 删除指定怪物记录
   * @param date 当前日期
   * @param id 记录id
   */
  deleteMonster = (date: string, id: string): Promise<void> => getBindings().DeleteMonster(date, id);

// #endregion
