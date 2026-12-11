import { type FormInstance } from "antd";
import { useEffect, useRef, useState } from "react";
import type { FormValues } from "../types/App";
import { DEFAULT_MONSTER_TYPE } from "../configs";
import { cascadeOnTypeChange, getFormSnapshot } from "../services/wailsBridge";
import { reportDebugLog } from "../utils/debugLogger";

// #region 首页表单初始化 Hook

const
  /** 空清理函数 */
  noopCleanup = (): void => {
    // 无需清理
  },
  /**
   * 安全读取持久化表单快照（读取失败按无快照处理）
   * @returns 表单快照或 null
   */
  readSnapshotSafe = async (): Promise<FormValues | null> => {
    try {
      return await getFormSnapshot();
    } catch {
      return null;
    }
  },
  /**
   * 将持久化快照回填到表单
   * @param form 首页表单实例
   * @param snapshot 持久化快照
   */
  applySnapshot = (form: FormInstance<FormValues>, snapshot: FormValues): void => {
    form.setFieldsValue({
      count: snapshot.count,
      isInCurrentWorld: snapshot.isInCurrentWorld,
      name: snapshot.name,
      type: snapshot.type,
    });
  },
  /**
   * 无有效快照时按级联默认值回填名称与数量
   * @param form 首页表单实例
   * @param isCancelled 是否已取消（组件已卸载）
   * @returns 是否完成回填
   */
  applyCascadeFallback = async (
    form: FormInstance<FormValues>,
    isCancelled: () => boolean
  ): Promise<boolean> => {
    const currentType = form.getFieldValue("type") ?? DEFAULT_MONSTER_TYPE;
    try {
      const result = await cascadeOnTypeChange(currentType);
      if (isCancelled()) {
        return false;
      }
      form.setFieldsValue({
        count: result.count,
        name: result.name,
      });
      return true;
    } catch {
      return false;
    }
  },
  /**
   * 读取并恢复初始表单：优先恢复快照，无快照时回退级联默认值
   * @param form 首页表单实例
   * @param isCancelled 是否已取消（组件已卸载）
   * @returns 是否完成恢复
   */
  restoreInitialForm = async (
    form: FormInstance<FormValues>,
    isCancelled: () => boolean
  ): Promise<boolean> => {
    reportDebugLog("BOOT", "useInitialFormSnapshot 开始读取 GetFormSnapshot");
    const snapshot = await readSnapshotSafe();
    reportDebugLog("BOOT", `GetFormSnapshot 返回: hasName=${snapshot !== null && snapshot.name !== ""}`);
    if (isCancelled()) {
      return false;
    }
    if (snapshot !== null && snapshot.name !== "") {
      applySnapshot(form, snapshot);
      return true;
    }
    return applyCascadeFallback(form, isCancelled);
  },
  /**
   * 首页表单初始化：历史加载完成后，优先恢复上次持久化快照（切路由/重启不丢失）；
   * 无有效快照（首次使用）时按级联默认值回填名称与数量（仅执行一次）
   * @param form 首页表单实例
   * @param historyLoading 历史记录是否仍在加载
   * @returns 初始表单是否已恢复完成（完成前禁止向 Go 侧推送快照，避免空表单覆盖持久化快照）
   */
  useInitialFormSnapshot = (form: FormInstance<FormValues>, historyLoading: boolean): boolean => {
    const
      initializedRef = useRef(false),
      [formReady, setFormReady] = useState(false);

    useEffect(() => {
      if (historyLoading || initializedRef.current) {
        return noopCleanup;
      }
      initializedRef.current = true;
      let cancelled = false;
      restoreInitialForm(form, () => cancelled)
        .then((restored) => {
          if (restored) {
            setFormReady(true);
          }
        })
        .catch(noopCleanup);
      return (): void => {
        cancelled = true;
      };
    }, [form, historyLoading]);

    return formReady;
  };

// #endregion

export default useInitialFormSnapshot;
