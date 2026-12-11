import type { DishItem } from "../../types/App";
import type { MonsterType } from "../../configs";

/** 可点菜编辑器属性 */
export interface DishItemsEditorProps {
  /** 当前编辑的怪物类型 */
  monsterType: MonsterType;
  /** 该类型的可点菜列表 */
  items: DishItem[];
  /** 可点菜行前缀字样 */
  rowTitle: string;
  /** 可选的对应怪物名称列表（来自历史名称） */
  monsterNameOptions: string[];
  /** 保存可点菜行字样与该类型可点菜列表回调 */
  onSave: (rowTitle: string, items: DishItem[]) => Promise<void>;
}
