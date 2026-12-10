import {
  CURRENT_WORLD_BADGE_TEXT,
  DATA_SYNC_INTERVAL,
  DEFAULT_MONSTER_TYPE,
  TIMER_SYNC_INTERVAL,
  ZERO,
} from "../../configs";
import React, { useCallback, useEffect, useRef, useState } from "react";
import type { CountCardData, SummaryFormQuery, SummaryResult } from "../../types/App";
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

// #region 浮窗面板与纯函数工具

const
  /** 空值占位文案 */
  EMPTY_PLACEHOLDER = "--",
  /** 空快照名称与数量占位文案 */
  EMPTY_MONSTER_LABEL = `${EMPTY_PLACEHOLDER} × ${EMPTY_PLACEHOLDER}`,
  /**
   * 解析表单快照中的单车数量（非法或非正数归一为 0）
   * @param count 数量字符串
   * @returns 单车数量
   */
  parseSnapshotCount = (count?: string): number => {
    const parsed = Number(count);
    if (!Number.isFinite(parsed) || parsed <= ZERO) {
      return ZERO;
    }
    return parsed;
  },
  /**
   * 按当前表单快照构建统计查询条件
   * @param snapshot 表单快照
   * @returns 统计查询条件
   */
  buildSummaryQuery = (snapshot: TimerFormSnapshot): SummaryFormQuery => ({
    formCount: parseSnapshotCount(snapshot?.count),
    formName: snapshot?.name ?? "",
    formType: snapshot?.type ?? DEFAULT_MONSTER_TYPE,
  }),
  /**
   * 计算当前怪物名称与数量展示文案
   * @param snapshot 表单快照
   * @returns 展示文案
   */
  resolveMonsterLabel = (snapshot: TimerFormSnapshot): string => {
    if (snapshot === null) {
      return EMPTY_MONSTER_LABEL;
    }
    const
      name = snapshot.name || EMPTY_PLACEHOLDER,
      count = snapshot.count || EMPTY_PLACEHOLDER;
    return `${name} × ${count}`;
  },
  /**
   * 读取单张卡片的上限预警文案
   * @param card 统计卡片数据
   * @returns 预警文案（无预警为空串）
   */
  resolveWarningText = (card?: CountCardData): string => card?.limitWarningText ?? "",
  /**
   * 提取当前命中的上限预警文案（同一表单仅命中一类怪物）
   * @param summary 统计摘要
   * @returns 预警文案（无预警为空串）
   */
  resolveActiveWarning = (summary: SummaryResult | null): string => {
    if (summary === null) {
      return "";
    }
    return resolveWarningText(summary.elite) || resolveWarningText(summary.default);
  },
  /**
   * 计算进度文本样式（命中上限预警时高亮）
   * @param warningText 上限预警文案
   * @returns 进度样式类名
   */
  resolveProgressClassName = (warningText: string): string => {
    if (warningText !== "") {
      return styles.progressWarning;
    }
    return "";
  },
  /**
   * 计算底部进度展示文案
   * @param title 怪物类型标题
   * @param card 统计卡片数据
   * @returns 进度展示文案
   */
  resolveProgressText = (title: string, card?: CountCardData): string => {
    if (!card) {
      return `${title} ${ZERO}/${ZERO}`;
    }
    return `${title} ${card.count}/${card.limit}`;
  },
  /**
   * 浮窗面板：纯文字展示当前怪物名称与数量、上限预警、计时及两类累计，左键按住拖动窗口，松手持久化位置
   * @returns 浮窗面板组件
   */
  FloatingPanel: React.FC = () => {
  const
    message = useSafeMessage(),
    { elapsedMs, mode } = useMonsterTimer(),
    { dragging, handleMouseDown } = useFloatingDrag(message.warning),
    /** 两类累计统计 */
    [summary, setSummary] = useState<SummaryResult | null>(null),
    /** 当前表单快照（名称、数量、类型） */
    [formSnapshot, setFormSnapshot] = useState<TimerFormSnapshot>(null),
    /** 最新表单快照引用（供周期统计读取，避免回调频繁重建） */
    formSnapshotRef = useRef<TimerFormSnapshot>(null),
    /** 上一轮计时模式（用于计时结束落库后立即刷新计数） */
    prevModeRef = useRef(mode),
    /** 当前怪物名称与数量展示文案 */
    monsterLabel = resolveMonsterLabel(formSnapshot),
    /** 是否在本世界（为 true 时在名称左侧展示「本世界」标签） */
    showInWorldBadge = formSnapshot?.isInCurrentWorld === true,
    /** 当前命中的上限预警文案（已上限 / 下一车上限） */
    activeWarning = resolveActiveWarning(summary),
    /** 精英怪上限预警文案 */
    eliteWarning = resolveWarningText(summary?.elite),
    /** 小怪上限预警文案 */
    defaultWarning = resolveWarningText(summary?.default),
    /** 携带当前表单快照查询两类累计统计（与主界面共用 Go 侧上限预警口径） */
    loadSummary = useCallback(async (): Promise<void> => {
      const
        query = buildSummaryQuery(formSnapshotRef.current),
        date = await getGameDate();
      setSummary(await getSummary(date, query));
    }, []),
    /** 同步当前表单快照 */
    syncFormSnapshot = useCallback(async (): Promise<void> => {
      const next = await getFormSnapshot();
      formSnapshotRef.current = next;
      setFormSnapshot(next);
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

  // 表单快照关键字段变化时即时刷新上限预警（含首次挂载）
  useEffect(() => {
    loadSummary().catch((): void => {
      // 统计加载失败等待下次同步
    });
  }, [loadSummary, formSnapshot?.type, formSnapshot?.name, formSnapshot?.count]);

  useEffect(() => {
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
        {activeWarning !== "" && <span className={styles.limitBadge}>{activeWarning}</span>}
      </div>
      <div className={styles.timeText}>{formatElapsedClock(elapsedMs)}</div>
      <div className={styles.progress}>
        <span className={resolveProgressClassName(eliteWarning)}>
          {resolveProgressText("精英怪", summary?.elite)}
        </span>
        <span className={resolveProgressClassName(defaultWarning)}>
          {resolveProgressText("小怪", summary?.default)}
        </span>
      </div>
    </div>
  );
  // #endregion
};

// #endregion

export default FloatingPanel;
