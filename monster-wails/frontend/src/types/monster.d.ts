import type { MonsterType } from "../configs";

// #region 怪物记录

/**
 * 怪物接口（与 Go types.Monster 对应）
 */
export interface Monster {
  /**
   * 怪物id
   */
  id: string;
  /**
   * 怪物名称
   */
  name: string;
  /**
   * 怪物数量
   */
  count: number;
  /**
   * 怪物类型
   */
  type: MonsterType;
  /**
   * 是否在本世界
   */
  isInCurrentWorld: boolean;
  /**
   * 时间（毫秒时间戳）
   */
  time: number;
  /**
   * 用时（毫秒，0 表示不计用时）
   */
  usedTime: number;
}

/**
 * 怪物表单提交值（与 Go types.MonsterFormValues 对应）
 */
export interface MonsterFormValues {
  /**
   * 怪物名称
   */
  name: string;
  /**
   * 怪物数量（字符串，Go 侧校验转数字）
   */
  count: string;
  /**
   * 怪物类型
   */
  type: MonsterType;
  /**
   * 是否在本世界
   */
  isInCurrentWorld: boolean;
}

/**
 * 表单数据接口（antd Form 使用，隐藏字段 usedTime 仅兼容旧结构）
 */
export interface FormValues {
  /**
   * 怪物名称
   */
  name: string;
  /**
   * 怪物数量（输入阶段为字符串）
   */
  count: string;
  /**
   * 怪物类型
   */
  type: MonsterType;
  /**
   * 是否在本世界
   */
  isInCurrentWorld: boolean;
  /**
   * 最终用时（隐藏字段）
   */
  usedTime?: number;
}

// #endregion

// #region 历史与级联默认值

/**
 * 名称与怪物属性的绑定记录
 */
export interface MonsterHistoryRecord {
  /**
   * 怪物类型
   */
  type: MonsterType;
  /**
   * 该怪物的数量选择历史（去重，最近使用在前）
   */
  counts: string[];
}

/**
 * 名称到怪物属性的映射（注意：JSON 键序非最近使用顺序，顺序以 HistoryState.nameOrder 为准）
 */
export type NameMonsterMap = Record<string, MonsterHistoryRecord>;

/**
 * 表单级联默认值配置
 */
export interface FormDefaults {
  /**
   * 怪物名称到默认数量的映射
   */
  countByName: Record<string, string>;
  /**
   * 怪物类型到默认名称的映射
   */
  nameByType: Partial<Record<MonsterType, string>>;
}

/**
 * 可点菜配置项（与 Go types.DishItem 对应；页面仅展示 label，截图时展示 label/monsterName）
 */
export interface DishItem {
  /**
   * 唯一标识
   */
  id: string;
  /**
   * 所属怪物类型（决定展示在哪张统计卡片）
   */
  type: MonsterType;
  /**
   * 展示名称
   */
  label: string;
  /**
   * 对应主页面怪物名称（用于定位消除）
   */
  monsterName: string;
}

/**
 * 历史模块完整状态（与 Go types.HistoryState 对应）
 */
export interface HistoryState {
  /**
   * 名称到怪物属性的映射
   */
  nameMonsterMap: NameMonsterMap;
  /**
   * 名称键序（即最近使用顺序，最近使用的名称在前）
   */
  nameOrder: string[];
  /**
   * 表单级联默认值
   */
  formDefaults: FormDefaults;
  /**
   * 可点菜配置列表
   */
  dishItems: DishItem[];
  /**
   * 截图中可点菜行的前缀字样（默认「可点菜」）
   */
  dishRowTitle: string;
}

/**
 * 级联取值结果（与 Go types.CascadeResult 对应）
 */
export interface CascadeResult {
  /**
   * 级联后的怪物名称
   */
  name: string;
  /**
   * 级联后的怪物数量
   */
  count: string;
  /**
   * 级联后的怪物类型（名称选中场景回填；空串表示名称无绑定记录）
   */
  type: MonsterType | "";
  /**
   * 级联回填提示（空串表示无需提示）
   */
  toastText: string;
}

// #endregion
