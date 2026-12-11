import { getBindings } from "./bindings";
import type { CascadeResult, DishItem, HistoryState } from "../../types/App";
import type { MonsterType } from "../../configs";

// #region 历史与级联

export const
  /**
   * 读取历史状态（名称映射 + 键序 + 级联默认值）
   * @returns 历史状态
   */
  loadHistory = (): Promise<HistoryState> => getBindings().LoadHistory(),
  /**
   * 保存可点菜行字样与配置列表
   * @param rowTitle 可点菜行前缀字样
   * @param items 可点菜配置列表
   * @returns 最新历史状态
   */
  saveDishConfig = (rowTitle: string, items: DishItem[]): Promise<HistoryState> =>
    getBindings().SaveDishConfig(rowTitle, items),
  /**
   * 设置指定类型的默认怪物名称
   * @param monsterType 怪物类型
   * @param name 默认怪物名称
   * @returns 最新历史状态
   */
  setDefaultName = (monsterType: MonsterType, name: string): Promise<HistoryState> =>
    getBindings().SetDefaultName(monsterType, name),
  /**
   * 设置指定名称的默认怪物数量
   * @param name 怪物名称
   * @param count 默认数量
   * @returns 最新历史状态
   */
  setDefaultCount = (name: string, count: string): Promise<HistoryState> =>
    getBindings().SetDefaultCount(name, count),
  /**
   * 更新名称记录（改名与数量列表整体替换）
   * @param oldName 原名称
   * @param name 新名称
   * @param counts 新数量历史列表
   * @returns 最新历史状态
   */
  updateMonsterRecord = (oldName: string, name: string, counts: string[]): Promise<HistoryState> =>
    getBindings().UpdateMonsterRecord(oldName, name, counts),
  /**
   * 删除名称记录
   * @param name 怪物名称
   * @returns 最新历史状态
   */
  removeMonsterRecord = (name: string): Promise<HistoryState> =>
    getBindings().RemoveMonsterRecord(name),
  /**
   * 更新指定名称的某个数量项
   * @param name 怪物名称
   * @param oldCount 原数量
   * @param newCount 新数量
   * @returns 最新历史状态
   */
  updateCount = (name: string, oldCount: string, newCount: string): Promise<HistoryState> =>
    getBindings().UpdateCount(name, oldCount, newCount),
  /**
   * 删除指定名称的某个数量项
   * @param name 怪物名称
   * @param count 待删除的数量
   * @returns 最新历史状态
   */
  removeCount = (name: string, count: string): Promise<HistoryState> =>
    getBindings().RemoveCount(name, count),
  /**
   * 切换类型后的级联取值（Go 侧计算，含 toast 文案）
   * @param monsterType 选中的怪物类型
   * @returns 级联结果
   */
  cascadeOnTypeChange = (monsterType: MonsterType): Promise<CascadeResult> =>
    getBindings().CascadeOnTypeChange(monsterType),
  /**
   * 选中名称后的级联取值（Go 侧计算，含 toast 文案）
   * @param name 选中的名称
   * @returns 级联结果（type 为空串表示无绑定记录）
   */
  cascadeOnNameSelect = (name: string): Promise<CascadeResult> =>
    getBindings().CascadeOnNameSelect(name);

// #endregion
