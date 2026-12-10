import { isHighlightRule, isNonEmptyString, isNonNegativeFiniteNumber, isRecord, isValidWeekday, throwInvalid } from "./guards";
import type { AccountRecord, Monster } from "../../types/App";
import { DEFAULT_MONSTER_TYPE, ELITE_MONSTER_TYPE, type MonsterType, ZERO } from "../../configs";

// #region 记录级解析（模块级单链）

const
  /**
   * 校验怪物记录必填字段（校验失败直接抛出）
   * @param record 原始记录对象
   * @param path 出错定位路径
   */
  validateMonsterFields = (record: Record<string, unknown>, path: string): void => {
    if (!isNonEmptyString(record.id) || !isNonEmptyString(record.name)) {
      throwInvalid(`${path}.id 或 name 缺失或为空`);
    }
    if (typeof record.count !== "number" || !Number.isInteger(record.count) || record.count < ZERO) {
      throwInvalid(`${path}.count 必须是非负整数`);
    }
    if (record.type !== DEFAULT_MONSTER_TYPE && record.type !== ELITE_MONSTER_TYPE) {
      throwInvalid(`${path}.type 必须是「${DEFAULT_MONSTER_TYPE}」或「${ELITE_MONSTER_TYPE}」`);
    }
    if (typeof record.isInCurrentWorld !== "boolean") {
      throwInvalid(`${path}.isInCurrentWorld 必须是布尔值`);
    }
    if (!isNonNegativeFiniteNumber(record.time) || !isNonNegativeFiniteNumber(record.usedTime)) {
      throwInvalid(`${path}.time 或 usedTime 必须是非负数字`);
    }
  },
  /**
   * 由已校验的原始对象构建怪物记录
   * @param record 已校验的原始对象
   * @returns 怪物记录
   */
  buildMonster = (record: Record<string, unknown>): Monster => ({
    count: record.count as number,
    id: record.id as string,
    isInCurrentWorld: record.isInCurrentWorld as boolean,
    name: record.name as string,
    time: record.time as number,
    type: record.type as MonsterType,
    usedTime: record.usedTime as number,
  }),
  /**
   * 解析并校验单条怪物记录
   * @param value 待判定值
   * @param path 出错定位路径
   * @returns 校验后的怪物记录
   */
  parseMonster = (value: unknown, path: string): Monster => {
    if (!isRecord(value)) {
      return throwInvalid(`${path} 必须是对象`);
    }
    const record = value;
    validateMonsterFields(record, path);
    return buildMonster(record);
  },
  /**
   * 解析并校验高亮星期数组
   * @param rawWeekdays 原始值
   * @param path 出错定位路径
   * @returns 校验后的星期数组
   */
  parseWeekdays = (rawWeekdays: unknown, path: string): number[] => {
    if (!Array.isArray(rawWeekdays) || rawWeekdays.some((weekday) => !isValidWeekday(weekday))) {
      return throwInvalid(`${path} 必须是 0-6 的整数数组`);
    }
    return rawWeekdays.filter((weekday): weekday is number => typeof weekday === "number");
  },
  /**
   * 校验账号记录必填字段（校验失败直接抛出）
   * @param record 原始记录对象
   * @param path 出错定位路径
   */
  validateAccountFields = (record: Record<string, unknown>, path: string): void => {
    if (!isNonEmptyString(record.id)) {
      throwInvalid(`${path}.id 缺失或为空`);
    }
    if (!isNonEmptyString(record.uid)) {
      throwInvalid(`${path}.uid 缺失或为空`);
    }
    if (!isNonEmptyString(record.accountName)) {
      throwInvalid(`${path}.accountName 缺失或为空`);
    }
    if (!isNonEmptyString(record.account)) {
      throwInvalid(`${path}.account 缺失或为空`);
    }
    if (!isNonEmptyString(record.password)) {
      throwInvalid(`${path}.password 缺失或为空`);
    }
  },
  /**
   * 由已校验的原始对象构建账号记录（仅必填字段，可选字段由 applyAccountOptionals 回填）
   * @param record 已校验的原始对象
   * @returns 账号记录
   */
  buildAccount = (record: Record<string, unknown>): AccountRecord => ({
    account: record.account as string,
    accountName: record.accountName as string,
    id: record.id as string,
    password: record.password as string,
    uid: record.uid as string,
  }),
  /**
   * 回填账号记录的可选字段（存在且类型合法才写入，非法值直接抛出）
   * @param record 原始记录对象
   * @param account 目标账号记录
   * @param path 出错定位路径
   */
  applyAccountOptionals = (record: Record<string, unknown>, account: AccountRecord, path: string): void => {
    if (typeof record.extraInfo === "string") {
      account.extraInfo = record.extraInfo;
    }
    if ("highlightRule" in record && record.highlightRule !== "" && !isHighlightRule(record.highlightRule)) {
      throwInvalid(`${path}.highlightRule 取值非法`);
    }
    if (isHighlightRule(record.highlightRule)) {
      account.highlightRule = record.highlightRule;
    }
    if ("highlightWeekdays" in record) {
      account.highlightWeekdays = parseWeekdays(record.highlightWeekdays, `${path}.highlightWeekdays`);
    }
    if (isNonNegativeFiniteNumber(record.updatedAt)) {
      account.updatedAt = record.updatedAt;
    }
  },
  /**
   * 解析并校验单条账号记录（可选字段缺省时容忍，非法值拒绝）
   * @param value 待判定值
   * @param path 出错定位路径
   * @returns 校验后的账号记录
   */
  parseAccount = (value: unknown, path: string): AccountRecord => {
    if (!isRecord(value)) {
      return throwInvalid(`${path} 必须是对象`);
    }
    const
      record = value,
      account = buildAccount(record);
    validateAccountFields(record, path);
    applyAccountOptionals(record, account, path);
    return account;
  };

// #endregion

export { parseAccount, parseMonster };
