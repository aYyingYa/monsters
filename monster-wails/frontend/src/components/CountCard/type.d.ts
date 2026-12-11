import type { CountCardData, DishItem, NameMonsterMap } from "../../types/App";
import type { MonsterType } from "../../configs";

/**
 * 组件CountCard的属性
 */
export interface CountCardProps {
  /**
   * 卡片展示数据（全部文案已在 Go 侧算好）
   */
  data: CountCardData;
  /**
   * 卡片对应的怪物类型（精英怪 / 小怪）
   */
  monsterType: MonsterType;
  /**
   * 全部可点菜配置（卡片内按 monsterType 过滤）
   */
  dishItems: DishItem[];
  /**
   * 截图中可点菜行的前缀字样
   */
  dishRowTitle: string;
  /**
   * 名称到怪物属性的映射（用于可点菜对应怪物名称候选）
   */
  nameMonsterMap: NameMonsterMap;
  /**
   * 保存可点菜行字样与指定类型的可点菜配置回调
   */
  onSaveDishConfig: (rowTitle: string, monsterType: MonsterType, items: DishItem[]) => Promise<void>;
}
