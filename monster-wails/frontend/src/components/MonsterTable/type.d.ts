import type { SortOrder } from "antd/es/table/interface";
import type { Monster } from "../../types/App";
import type { TableProps } from "antd";

/**
 * 怪物表格组件属性
 */
interface MonsterTableProps {
  /**
   * 怪物列表
   */
  monsters: Monster[];
  /**
   * 删除怪物回调
   * @param id 怪物 id
   */
  onDelete: (id: string) => void;
  /**
   * 编辑怪物回调
   * @param monster 怪物对象
   */
  onEdit: (monster: Monster) => void;
  /**
   * 表格变化回调
   */
  onTableChange: TableProps<Monster>["onChange"];
  /**
   * 受控排序状态
   */
  sortInfo: { columnKey: string; order: SortOrder } | null;
}

export type { MonsterTableProps };

/**
 * 名称模糊筛选下拉框属性
 */
export interface NameFilterDropdownProps {
  /**
   * 当前选中的筛选键
   */
  selectedKeys: React.Key[];
  /**
   * 更新筛选键
   */
  onSelect: (keys: React.Key[]) => void;
  /**
   * 确认筛选
   */
  onConfirm: (options?: { closeDropdown: boolean }) => void;
  /**
   * 清空筛选
   */
  onClear?: (options?: { closeDropdown: boolean }) => void;
}
