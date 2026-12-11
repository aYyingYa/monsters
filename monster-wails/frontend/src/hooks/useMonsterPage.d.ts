import type { FormInstance, TableProps } from "antd";
import type { SortOrder } from "antd/es/table/interface";
import type {
  DishItem,
  FormValues,
  Monster,
  SummaryResult,
  TimerMode,
} from "../types/App";
import type { MonsterType } from "../configs";
import type useMonsterHistory from "./useMonsterHistory";

/** 锄地首页数据钩子返回值 */
export interface UseMonsterPageResult {
  activeDate: string;
  availableDates: string[];
  dishItems: DishItem[];
  dishRowTitle: string;
  editMonster: Monster | null;
  editModalOpen: boolean;
  elapsedMs: number;
  form: FormInstance<FormValues>;
  /** 初始表单是否已恢复完成（完成前禁止推送快照到 Go 侧） */
  formReady: boolean;
  formDefaults: ReturnType<typeof useMonsterHistory>["formDefaults"];
  mode: TimerMode;
  monsters: Monster[];
  nameMonsterMap: ReturnType<typeof useMonsterHistory>["nameMonsterMap"];
  nameOrder: string[];
  sortInfo: { columnKey: string; order: SortOrder } | null;
  summary: SummaryResult | null;
  onCancelEdit: () => void;
  onCancelRecord: () => Promise<void>;
  onConfirmRecord: () => Promise<void>;
  onDeleteMonster: (id: string) => Promise<void>;
  onEditMonster: (monster: Monster) => void;
  onInsertNoTimeRecord: () => Promise<void>;
  onPauseTimer: () => Promise<void>;
  onRemoveCount: (name: string, count: string) => Promise<void>;
  onRemoveRecord: (name: string) => Promise<void>;
  onResetTimer: () => Promise<void>;
  onResumeTimer: () => Promise<void>;
  onSaveDishConfig: (rowTitle: string, monsterType: MonsterType, items: DishItem[]) => Promise<void>;
  onSelectDate: (date: string) => Promise<void>;
  onSetDefaultCount: (name: string, count: string) => Promise<void>;
  onSetDefaultName: (type: MonsterType, name: string) => Promise<void>;
  onStartTimer: () => Promise<void>;
  onTableChange: TableProps<Monster>["onChange"];
  onSubmitEdit: (values: FormValues) => Promise<void>;
  onUpdateCount: (name: string, oldCount: string, newCount: string) => Promise<void>;
  onUpdateRecord: (oldName: string, name: string, counts: string[]) => Promise<void>;
}
