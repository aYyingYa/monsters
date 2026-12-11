import { type FormInstance } from "antd";
import { useEffect, useRef } from "react";
import type { FormValues } from "../types/App";
import { DEFAULT_MONSTER_TYPE } from "../configs";
import { cascadeOnTypeChange, getFormSnapshot } from "../services/wailsBridge";

// #region 首页表单初始化 Hook

const
  /** 空清理函数 */
  noopCleanup = (): void => {
    // 无需清理
  },
  /**
   * 首页表单初始化：历史加载完成后，优先恢复上次持久化快照（切路由/重启不丢失）；
   * 无有效快照（首次使用）时按级联默认值回填名称与数量（仅执行一次）
   * @param form 首页表单实例
   * @param historyLoading 历史记录是否仍在加载
   */
  useInitialFormSnapshot = (form: FormInstance<FormValues>, historyLoading: boolean): void => {
    const initializedRef = useRef(false);

    useEffect(() => {
      if (historyLoading || initializedRef.current) {
        return noopCleanup;
      }
      initializedRef.current = true;
      let cancelled = false;
      getFormSnapshot()
        .then((snapshot) => {
          if (cancelled) {
            return;
          }
          if (snapshot !== null && snapshot.name !== "") {
            form.setFieldsValue({
              count: snapshot.count,
              isInCurrentWorld: snapshot.isInCurrentWorld,
              name: snapshot.name,
              type: snapshot.type,
            });
            return;
          }
          const currentType = form.getFieldValue("type") ?? DEFAULT_MONSTER_TYPE;
          cascadeOnTypeChange(currentType)
            .then((result) => {
              if (!cancelled) {
                form.setFieldsValue({
                  count: result.count,
                  name: result.name,
                });
              }
            })
            .catch(noopCleanup);
        })
        .catch(noopCleanup);
      return (): void => {
        cancelled = true;
      };
    }, [form, historyLoading]);
  };

// #endregion

export default useInitialFormSnapshot;
