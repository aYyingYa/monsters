import { DEFAULT_MONSTER_TYPE, ZERO } from "../../configs";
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
  /** 计时与表单快照同步间隔（毫秒） */
  TIMER_SYNC_INTERVAL = 250,
  /** 累计计数同步间隔（毫秒） */
  SUMMARY_SYNC_INTERVAL = 1500,
  /** 空值占位文案 */
  EMPTY_PLACEHOLDER = "--",
  /**
   * 浮窗面板：纯文字展示当前怪物名称与数量、计时及两类累计，左键按住拖动窗口，松手持久化位置
   * @returns 浮窗面板组件
   */
  FloatingPanel: React.FC = () => {
  const
    message = useSafeMessage(),
    { elapsedMs, mode, refreshTimerState } = useMonsterTimer(),
    { dragging, handleMouseDown } = useFloatingDrag(message.warning),
    /** 两类累计统计 */
    [summary, setSummary] = useState<SummaryResult | null>(null),
    /** 当前表单快照（名称与数量） */
    [formSnapshot, setFormSnapshot] = useState<TimerFormSnapshot>(null),
    /** 计时刷新函数引用（useMonsterTimer 每次渲染返回新函数，用 ref 固定避免轮询被重置） */
    refreshTimerStateRef = useRef(refreshTimerState),
    /** 上一轮计时模式（用于计时结束落库后立即刷新计数） */
    prevModeRef = useRef(mode),
    /** 当前怪物名称与数量展示文案 */
    monsterLabel = `${formSnapshot?.name || EMPTY_PLACEHOLDER} × ${formSnapshot?.count || EMPTY_PLACEHOLDER}`,
    /** 查询两类累计统计（空表单条件，仅取卡片计数） */
    loadSummary = useCallback(async (): Promise<void> => {
      const date = await getGameDate();
      setSummary(await getSummary(date, { formCount: ZERO, formName: "", formType: DEFAULT_MONSTER_TYPE }));
    }, []),
    /** 同步计时状态与当前表单快照 */
    syncTimerAndForm = useCallback(async (): Promise<void> => {
      const [snapshot] = await Promise.all([
        getFormSnapshot(),
        refreshTimerStateRef.current(),
      ]);
      setFormSnapshot(snapshot);
    }, []);

  // #region 初始化：统计与定时同步（主界面表单与全局快捷键操作实时反映到浮窗）
  useEffect(() => {
    refreshTimerStateRef.current = refreshTimerState;
  }, [refreshTimerState]);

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
    syncTimerAndForm().catch((): void => {
      // 首次同步失败等待下次轮询
    });
    const
      timerSyncId = window.setInterval(() => {
        syncTimerAndForm().catch((): void => {
          // 计时或表单拉取失败等待下次同步
        });
      }, TIMER_SYNC_INTERVAL),
      summarySyncId = window.setInterval(() => {
        loadSummary().catch((): void => {
          // 统计拉取失败等待下次同步
        });
      }, SUMMARY_SYNC_INTERVAL);
    return (): void => {
      window.clearInterval(timerSyncId);
      window.clearInterval(summarySyncId);
    };
  }, [loadSummary, syncTimerAndForm]);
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
      <div className={styles.formText}>{monsterLabel}</div>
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
