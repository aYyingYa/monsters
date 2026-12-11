import { useCallback, useEffect, useState } from "react";
import {
  addAccount as bridgeAddAccount,
  deleteAccount as bridgeDeleteAccount,
  updateAccount as bridgeUpdateAccount,
  listAccounts,
} from "../services/wailsBridge";
import type { AccountFormValues, AccountView } from "../types/App";

// #region 类型定义与常量
/**
 * 账号存储 Hook 返回结果
 */
interface UseAccountStorageResult {
  /**
   * 账号卡片视图列表（脱敏与高亮已算好）
   */
  accounts: AccountView[];
  /**
   * 新增账号记录
   * @param values 表单值
   */
  addAccount: (values: AccountFormValues) => Promise<void>;
  /**
   * 是否正在初始化加载
   */
  loading: boolean;
  /**
   * 删除账号记录
   * @param id 记录id
   */
  removeAccount: (id: string) => Promise<void>;
  /**
   * 更新账号记录
   * @param id 记录id
   * @param values 表单值
   */
  updateAccount: (id: string, values: AccountFormValues) => Promise<void>;
}

/** 高亮状态定时刷新间隔（毫秒）：高亮随时间变化，每分钟重算一次 */
const HIGHLIGHT_REFRESH_INTERVAL = 60_000,
  /**
   * 呱唧地账号本地存储 Hook（持久化与视图计算在 Go 侧）
   * @returns 账号状态与操作函数
   */
  useAccountStorage = (): UseAccountStorageResult => {
  const
    [accounts, setAccounts] = useState<AccountView[]>([]),
    [loading, setLoading] = useState(true),
    /**
     * 从 Go 侧刷新账号视图列表
     */
    refresh = useCallback(async (): Promise<void> => {
      setAccounts((await listAccounts()) ?? []);
    }, []),
    /**
     * 新增账号记录
     * @param values 表单值
     */
    addAccount = useCallback(async (values: AccountFormValues): Promise<void> => {
      await bridgeAddAccount(values);
      await refresh();
    }, [refresh]),
    /**
     * 更新账号记录
     * @param id 记录id
     * @param values 表单值
     */
    updateAccount = useCallback(async (id: string, values: AccountFormValues): Promise<void> => {
      await bridgeUpdateAccount(id, values);
      await refresh();
    }, [refresh]),
    /**
     * 删除账号记录
     * @param id 记录id
     */
    removeAccount = useCallback(async (id: string): Promise<void> => {
      await bridgeDeleteAccount(id);
      await refresh();
    }, [refresh]);

  // #region 初始化加载与高亮定时刷新
  useEffect(() => {
    let isCancelled = false;
    (async (): Promise<void> => {
      const views = (await listAccounts()) ?? [];
      if (!isCancelled) {
        setAccounts(views);
        setLoading(false);
      }
    })().catch((): void => {
      // 初始化失败时保持空状态，避免页面崩溃
      if (!isCancelled) {
        setLoading(false);
      }
    });
    // 高亮判定随时间变化，定时重算
    const intervalId = window.setInterval(() => {
      listAccounts()
        .then((views) => {
          if (!isCancelled) {
            setAccounts(views ?? []);
          }
        })
        .catch((): void => {
          // 刷新失败保持现状，下一周期重试
        });
    }, HIGHLIGHT_REFRESH_INTERVAL);
    return (): void => {
      isCancelled = true;
      window.clearInterval(intervalId);
    };
  }, []);
  // #endregion

  return {
    accounts,
    addAccount,
    loading,
    removeAccount,
    updateAccount,
  };
};
// #endregion

export default useAccountStorage;
export type { UseAccountStorageResult };