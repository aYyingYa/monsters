import {
  CURRENT_WORLD_BADGE_TEXT,
  DATA_SYNC_INTERVAL,
  DEFAULT_MONSTER_TYPE,
  TIMER_SYNC_INTERVAL,
  ZERO,
} from "../../configs";
import React, { useCallback, useEffect, useRef, useState } from "react";
import type { SummaryResult } from "../../types/App";
import type { TimerFormSnapshot } from "../../types/settings";
import styles from "./index.module.less";
import useFloatingDrag from "./useFloatingDrag";
import useMonsterTimer from "../../hooks/useMonsterTimer";
import useSafeMessage from "../../hooks/useSafeMessage";
import { formatElapsedClock } from "../../utils/calc";
import {
  getFormSnapshot,
  getGameDate,
  getSummary,
} from "../../services/wailsBridge";

// #region 浮窗面板

const
  /** 空值占位文案 */
  EMPTY_PLACEHOLDER = "--",
  /**
   * 浮窗面板：纯文字展示当前怪物名称与数量、计时及两类累计，左键按住拖动窗口，松手持久化位置
   * @returns 浮窗面板组件
   */
  FloatingPanel: React.FC = () => {
  const
    message = useSafeMessage(),
    { elapsedMs, mode } = useMonsterTimer(),
    { dragging, handleMouseDown } = useFloatingDrag(message.warning),
    /** 两类累计统计 */
    [summary, setSummary] = useState<SummaryResult | null>(null),
    /** 当前表单快照（名称与数量） */
    [formSnapshot, setFormSnapshot] = useState<TimerFormSnapshot>(null),
    /** 上一轮计时模式（用于计时结束落库后立即刷新计数） */
    prevModeRef = useRef(mode),
    /** 当前怪物名称与数量展示文案 */
    monsterLabel = `${formSnapshot?.name || EMPTY_PLACEHOLDER} × ${formSnapshot?.count || EMPTY_PLACEHOLDER}`,
    /** 是否在本世界（为 true 时在名称左侧展示「本世界」标签） */
    showInWorldBadge = formSnapshot?.isInCurrentWorld === true,
    /** 查询两类累计统计（空表单条件，仅取卡片计数） */
    loadSummary = useCallback(async (): Promise<void> => {
      const date = await getGameDate();
      setSummary(await getSummary(date, { formCount: ZERO, formName: "", formType: DEFAULT_MONSTER_TYPE }));
    }, []),
    /** 同步当前表单快照 */
    syncFormSnapshot = useCallback(async (): Promise<void> => {
      setFormSnapshot(await getFormSnapshot());
    }, []);

  // #region 初始化：统计与定时同步（计时由 useMonsterTimer 内部同步，此处同步表单与累计）
  useEffect(() => {
    if (prevModeRef.current !== "idle" && mode === "idle") {
      loadSummary().catch((): void => {
        // 计时结束刷新统计失败时由周期同步兜底
      });
    }
    prevModeRef.current = mode;
  }, [loadSummary, mode]);

  useEffect(() => {
    loadSummary().catch((): void => {
      // 统计加载失败保持空展示
    });
    syncFormSnapshot().catch((): void => {
      // 首次同步失败等待下次轮询
    });
    const
      formSyncId = window.setInterval(() => {
        syncFormSnapshot().catch((): void => {
          // 表单拉取失败等待下次同步
        });
      }, TIMER_SYNC_INTERVAL),
      summarySyncId = window.setInterval(() => {
        loadSummary().catch((): void => {
          // 统计拉取失败等待下次同步
        });
      }, DATA_SYNC_INTERVAL);
    return (): void => {
      window.clearInterval(formSyncId);
      window.clearInterval(summarySyncId);
    };
  }, [loadSummary, syncFormSnapshot]);
  // #endregion

  // #region 渲染
  let panelClassName = styles.panel;
  if (dragging) {
    panelClassName = `${styles.panel} ${styles.dragging}`;
  }
  return (
    <div
      className={panelClassName}
      onMouseDown={handleMouseDown}
      title="按住左键拖动浮窗"
    >
      <div className={styles.formText}>
        {showInWorldBadge && <span className={styles.worldBadge}>{CURRENT_WORLD_BADGE_TEXT}</span>}
        <span>{monsterLabel}</span>
      </div>
      <div className={styles.timeText}>{formatElapsedClock(elapsedMs)}</div>
      <div className={styles.progress}>
        <span>
          精英怪 {summary?.elite.count ?? ZERO}/{summary?.elite.limit ?? ZERO}
        </span>
        <span>
          小怪 {summary?.default.count ?? ZERO}/{summary?.default.limit ?? ZERO}
        </span>
      </div>
    </div>
  );
  // #endregion
};

// #endregion

export default FloatingPanel;
