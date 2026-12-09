import { getBindings } from "./bindings";
import type { AccountFormValues, AccountView } from "../../types/App";

// #region 账号管理

/**
 * 读取全部账号卡片视图（脱敏 + 高亮判定已算好）
 * @returns 账号视图数组
 */
export const listAccounts = (): Promise<AccountView[]> => getBindings().ListAccounts(),
  /**
   * 新增账号
   * @param values 表单值
   */
  addAccount = (values: AccountFormValues): Promise<void> => getBindings().AddAccount(values),
  /**
   * 更新账号
   * @param id 记录id
   * @param values 表单值
   */
  updateAccount = (id: string, values: AccountFormValues): Promise<void> =>
    getBindings().UpdateAccount(id, values),
  /**
   * 删除账号
   * @param id 记录id
   */
  deleteAccount = (id: string): Promise<void> => getBindings().DeleteAccount(id);

// #endregion
