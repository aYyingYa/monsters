import type { DishItem, NameMonsterMap, SummaryResult } from "../../types/App";
import type { MonsterType } from "../../configs";

/**
 * 组件MonsterCountSummary的属性
 */
export interface MonsterCountSummaryProps {
  /**
   * 统计摘要（Go 侧构建；为 null 表示尚未加载完成）
   */
  summary: SummaryResult | null;
  /**
   * 可点菜配置列表
   */
  dishItems: DishItem[];
  /**
   * 截图中可点菜行的前缀字样
   */
  dishRowTitle: string;
  /**
   * 名称到怪物属性的映射
   */
  nameMonsterMap: NameMonsterMap;
  /**
   * 保存可点菜行字样与指定类型的可点菜配置回调
   */
  onSaveDishConfig: (rowTitle: string, monsterType: MonsterType, items: DishItem[]) => Promise<void>;
}
