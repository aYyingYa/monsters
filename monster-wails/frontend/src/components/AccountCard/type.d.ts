import type { AccountRecord, AccountView } from "../../types/App";

/**
 * 账号卡片组件属性
 */
export interface AccountCardProps {
  /**
   * 账号卡片视图（脱敏与高亮已在 Go 侧算好）
   */
  view: AccountView;
  /**
   * 编辑回调
   * @param account 账号记录
   */
  onEdit: (account: AccountRecord) => void;
  /**
   * 删除回调
   */
  onDelete: () => void;
}
