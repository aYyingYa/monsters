import { isRecord, isStringArray, isValidDateString, parseEnvelope, throwInvalid } from "./guards";
import type { ChudiTransferData, TransferHistory } from "./types";
import type { FormDefaults, MonsterHistoryRecord, NameMonsterMap } from "../monsterHistoryService";
import { parseMonster } from "./parseRecords";
import type { Monster } from "../../types/App";
import { DEFAULT_MONSTER_TYPE, ELITE_MONSTER_TYPE, type MonsterType, TRANSFER_KIND_CHUDI } from "../../configs";

// #region 锄地数据体解析（模块级单链）

const
  /**
   * 解析日期索引数组
   * @param rawDates 原始值
   * @returns 校验后的日期数组
   */
  parseDatesInput = (rawDates: unknown): string[] => {
    if (!Array.isArray(rawDates) || rawDates.some((date) => !isValidDateString(date))) {
      return throwInvalid("dates 必须是 YYYY-MM-DD 日期数组");
    }
    return rawDates.filter((date): date is string => typeof date === "string");
  },
  /**
   * 解析单个日期条目的怪物记录数组
   * @param date 日期键
   * @param monsters 原始记录数组
   * @returns 校验后的怪物记录数组
   */
  parseFilesEntry = (date: string, monsters: unknown): Monster[] => {
    if (!isValidDateString(date)) {
      return throwInvalid(`files 存在非法日期键「${date}」`);
    }
    if (!Array.isArray(monsters)) {
      return throwInvalid(`files.${date} 必须是数组`);
    }
    return monsters.map((monster, index) => parseMonster(monster, `files.${date}[${index}]`));
  },
  /**
   * 解析日期到怪物记录的映射
   * @param rawFiles 原始值
   * @returns 校验后的记录映射
   */
  parseFilesInput = (rawFiles: unknown): Record<string, Monster[]> => {
    if (!isRecord(rawFiles)) {
      return throwInvalid("files 必须是对象");
    }
    const files: Record<string, Monster[]> = {};
    for (const [date, monsters] of Object.entries(rawFiles)) {
      files[date] = parseFilesEntry(date, monsters);
    }
    return files;
  },
  /**
   * 解析名称映射中的单条记录
   * @param name 名称键
   * @param record 原始记录对象
   * @returns 校验后的历史记录
   */
  parseNameMonsterMapEntry = (name: string, record: unknown): MonsterHistoryRecord => {
    if (!isRecord(record)) {
      return throwInvalid(`history.nameMonsterMap.${name} 必须是对象`);
    }
    if (record.type !== DEFAULT_MONSTER_TYPE && record.type !== ELITE_MONSTER_TYPE) {
      return throwInvalid(`history.nameMonsterMap.${name}.type 取值非法`);
    }
    if (!isStringArray(record.counts)) {
      return throwInvalid(`history.nameMonsterMap.${name}.counts 必须是字符串数组`);
    }
    return { counts: record.counts, type: record.type as MonsterType };
  },
  /**
   * 解析名称怪物映射（丢弃无 counts 数组的脏记录）
   * @param rawMap 原始值
   * @returns 校验后的名称映射
   */
  parseNameMonsterMapInput = (rawMap: unknown): NameMonsterMap => {
    if (!isRecord(rawMap)) {
      return throwInvalid("history.nameMonsterMap 必须是对象");
    }
    const nameMonsterMap: NameMonsterMap = {};
    for (const [name, record] of Object.entries(rawMap)) {
      nameMonsterMap[name] = parseNameMonsterMapEntry(name, record);
    }
    return nameMonsterMap;
  },
  /**
   * 解析名称键序（仅保留仍存在于映射中的名称）
   * @param rawNameOrder 原始值
   * @param nameMonsterMap 已校验的名称映射
   * @returns 校验后的键序数组
   */
  parseNameOrderInput = (rawNameOrder: unknown, nameMonsterMap: NameMonsterMap): string[] => {
    if (!Array.isArray(rawNameOrder)) {
      return [];
    }
    return rawNameOrder.filter(
      (name): name is string => typeof name === "string" && name in nameMonsterMap
    );
  },
  /**
   * 解析名称到默认数量的映射
   * @param rawCountByName 原始值
   * @returns 校验后的数量映射
   */
  parseCountByNameInput = (rawCountByName: unknown): Record<string, string> => {
    const countByName: Record<string, string> = {};
    if (!isRecord(rawCountByName)) {
      return countByName;
    }
    for (const [name, count] of Object.entries(rawCountByName)) {
      if (typeof count === "string") {
        countByName[name] = count;
      }
    }
    return countByName;
  },
  /**
   * 解析类型到默认名称的映射
   * @param rawNameByType 原始值
   * @returns 校验后的名称映射
   */
  parseNameByTypeInput = (rawNameByType: unknown): Partial<Record<MonsterType, string>> => {
    const nameByType: Partial<Record<MonsterType, string>> = {};
    if (!isRecord(rawNameByType)) {
      return nameByType;
    }
    for (const [type, name] of Object.entries(rawNameByType)) {
      if (type !== DEFAULT_MONSTER_TYPE && type !== ELITE_MONSTER_TYPE) {
        return throwInvalid(`history.formDefaults.nameByType 存在非法类型键「${type}」`);
      }
      if (typeof name !== "string") {
        return throwInvalid(`history.formDefaults.nameByType.${type} 必须是字符串`);
      }
      nameByType[type as MonsterType] = name;
    }
    return nameByType;
  },
  /**
   * 解析表单级联默认值
   * @param rawDefaults 原始值
   * @returns 校验后的级联默认值
   */
  parseFormDefaultsInput = (rawDefaults: unknown): FormDefaults => {
    if (!isRecord(rawDefaults)) {
      return throwInvalid("history.formDefaults 必须是对象");
    }
    return {
      countByName: parseCountByNameInput(rawDefaults.countByName),
      nameByType: parseNameByTypeInput(rawDefaults.nameByType),
    };
  },
  /**
   * 解析历史块（缺省时按空状态处理，兼容仅导出记录的文件）
   * @param rawHistory 原始值
   * @returns 校验后的历史结构
   */
  parseHistoryInput = (rawHistory: unknown): TransferHistory => {
    if (!isRecord(rawHistory)) {
      return throwInvalid("history 必须是对象");
    }
    const
      rawMap: unknown = rawHistory.nameMonsterMap ?? {},
      nameMonsterMap = parseNameMonsterMapInput(rawMap);
    return {
      formDefaults: parseFormDefaultsInput(rawHistory.formDefaults ?? {}),
      nameMonsterMap,
      nameOrder: parseNameOrderInput(rawHistory.nameOrder, nameMonsterMap),
    };
  },
  /**
   * 解析锄地导入文件文本（含信封与数据体完整校验）
   * @param text 文件文本内容
   * @returns 校验后的锄地数据体
   */
  parseChudiTransferText = (text: string): ChudiTransferData => {
    const
      data = parseEnvelope(text, TRANSFER_KIND_CHUDI),
      datesInput = parseDatesInput(data.dates),
      files = parseFilesInput(data.files),
      history = parseHistoryInput(data.history ?? {}),
      dateSet = new Set<string>([...datesInput, ...Object.keys(files)]),
      dates = [...dateSet].sort();
    // 索引与文件键取并集去重排序，避免导出端索引缺漏导致数据不可见
    return { dates, files, history };
  };

// #endregion

export { parseChudiTransferText };
