import { useCallback, useEffect, useRef, useState } from "react";
import {
  ensureDate,
  getGameDate,
  listDates,
  loadMonsters,
} from "../services/wailsBridge";
import { DATA_SYNC_INTERVAL, ZERO } from "../configs";
import type { Monster } from "../types/App";
import useGameDateRollover from "./useGameDateRollover";
import { reportDebugLog } from "../utils/debugLogger";

// #region 类型定义
/**
 * 怪物存储 Hook 返回结果
 */
interface UseMonsterStorageResult {
  /**
   * 当前选中的日期
   */
  activeDate: string;
  /**
   * 可选的日期文件列表
   */
  availableDates: string[];
  /**
   * 当前日期对应的怪物列表
   */
  monsters: Monster[];
  /**
   * 切换到指定日期文件
   * @param date 目标日期
   */
  selectDate: (date: string) => Promise<void>;
  /**
   * 追加记录到当前日期（Go 侧已落库，此处仅同步前端状态）
   * @param monster 新记录
   */
  appendMonsterLocal: (monster: Monster) => void;
  /**
   * 更新当前日期的记录（Go 侧已落库，此处仅同步前端状态）
   * @param monster 更新后的记录
   */
  updateMonsterLocal: (monster: Monster) => void;
  /**
   * 从当前日期移除记录（Go 侧已落库，此处仅同步前端状态）
   * @param id 记录id
   */
  removeMonsterLocal: (id: string) => void;
  /**
   * 从 Go 侧重新拉取指定日期的记录（快捷键落库后同步界面）
   * @param date 目标日期
   */
  refreshMonsters: (date: string) => Promise<void>;
}

/**
 * 初始化日期结果
 */
interface InitialDates {
  /**
   * 全部日期（含今日，升序）
   */
  dates: string[];
  /**
   * 今日游戏日期
   */
  today: string;
}
// #endregion

// #region Hook 实现
const
  /**
   * 加载初始日期：获取今日游戏日期，不在索引时补建空文件（与 React 版 ensureDate 一致）
   * @returns 全部日期与今日日期
   */
  loadInitialDates = async (): Promise<InitialDates> => {
    const
      stored = await listDates(),
      today = await getGameDate();
    if (stored.includes(today)) {
      return { dates: stored, today };
    }
    await ensureDate(today);
    return { dates: [...stored, today].sort(), today };
  },
  /**
   * 怪物本地存储 Hook（持久化在 Go 侧，本 Hook 维护前端镜像状态）
   * @returns 存储状态与操作函数
   */
  useMonsterStorage = (): UseMonsterStorageResult => {
    // #region 状态与同步函数
    const
      [activeDate, setActiveDate] = useState(""),
      [monsterMap, setMonsterMap] = useState<Map<string, Monster[]>>(new Map()),
      /** 最近一次已知的游戏今日日期 */
      todayRef = useRef(""),
      /** 是否跟随今日（手动选择历史日期时锁定，选回今日时恢复跟随） */
      followingTodayRef = useRef(true),
      availableDates = [...monsterMap.keys()].sort(),
      monsters = monsterMap.get(activeDate) ?? [],
      /**
       * 切换日期文件（缓存未命中时从 Go 侧加载；手动选历史日期时锁定不自动跨天跳转）
       * @param date 目标日期
       */
      selectDate = async (date: string): Promise<void> => {
        followingTodayRef.current = date === todayRef.current;
        setActiveDate(date);
        if (monsterMap.has(date)) {
          return;
        }
        const monstersOfDate = await loadMonsters(date);
        setMonsterMap((prev) => {
          const next = new Map(prev);
          next.set(date, monstersOfDate);
          return next;
        });
      },
      /**
       * 追加记录到当前日期
       * @param monster 新记录
       */
      appendMonsterLocal = useCallback((monster: Monster): void => {
        setMonsterMap((prev) => {
          const next = new Map(prev);
          next.set(activeDate, [...(next.get(activeDate) ?? []), monster]);
          return next;
        });
      }, [activeDate]),
      /**
       * 更新当前日期的记录
       * @param monster 更新后的记录
       */
      updateMonsterLocal = useCallback((monster: Monster): void => {
        setMonsterMap((prev) => {
          const next = new Map(prev);
          next.set(
            activeDate,
            (next.get(activeDate) ?? []).map((item) => {
              if (item.id === monster.id) {
                return monster;
              }
              return item;
            })
          );
          return next;
        });
      }, [activeDate]),
      /**
       * 从当前日期移除记录；列表清空时连带移除日期（与 Go 侧删除空日期文件语义一致）
       * @param id 记录id
       */
      removeMonsterLocal = useCallback((id: string): void => {
        setMonsterMap((prev) => {
          const
            next = new Map(prev),
            remaining = (next.get(activeDate) ?? []).filter((item) => item.id !== id);
          if (remaining.length === ZERO) {
            next.delete(activeDate);
          } else {
            next.set(activeDate, remaining);
          }
          return next;
        });
      }, [activeDate]),
      /**
       * 从 Go 侧重新拉取指定日期的记录
       * @param date 目标日期
       */
      refreshMonsters = useCallback(async (date: string): Promise<void> => {
        const latest = await loadMonsters(date);
        setMonsterMap((prev) => {
          const next = new Map(prev);
          next.set(date, latest);
          return next;
        });
      }, []),
      /**
       * 检查游戏日期是否跨天（凌晨 4 点换日）：补建新日期；处于跟随今日模式时自动切换到新日期
       */
      checkGameDateRollover = useCallback(async (): Promise<void> => {
        const today = await getGameDate();
        if (today === "" || today === todayRef.current) {
          return;
        }
        todayRef.current = today;
        await ensureDate(today);
        await loadMonsters(today).then((todayMonsters) => {
          setMonsterMap((prev) => new Map(prev).set(today, todayMonsters));
        });
        if (followingTodayRef.current) {
          setActiveDate(today);
        }
      }, []);
    // #endregion

    // #region 跨天与窗口聚焦检查（通宵挂机到 4 点自动翻篇，手动锁定历史日期时不打断）
    useGameDateRollover(checkGameDateRollover);
    // #endregion

    // #region 周期同步当前日期记录（全局快捷键落库后自动刷新表格与统计）
    useEffect(() => {
      if (activeDate === "") {
        return (): void => {
          // 日期未初始化时无需同步
        };
      }
      const syncId = window.setInterval(() => {
        refreshMonsters(activeDate).catch((): void => {
          // 拉取失败等待下次同步
        });
      }, DATA_SYNC_INTERVAL);
      return (): void => {
        window.clearInterval(syncId);
      };
    }, [activeDate, refreshMonsters]);
    // #endregion

    // #region 初始化：确保今日日期存在并加载全部日期文件
    useEffect(() => {
      let isCancelled = false;
      reportDebugLog("BOOT", "useMonsterStorage 开始加载日期与记录");
      (async (): Promise<void> => {
        const
          { dates, today } = await loadInitialDates(),
          entries = await Promise.all(
            dates.map(async (date): Promise<[string, Monster[]]> => [date, await loadMonsters(date)])
          );
        if (!isCancelled) {
          todayRef.current = today;
          setMonsterMap(new Map(entries));
          setActiveDate(today);
          reportDebugLog("BOOT", `useMonsterStorage 初始化完成: today=${today}, dates=${dates.length}`);
        }
      })().catch((error: unknown) => {
        reportDebugLog("ERROR", `useMonsterStorage 初始化失败: ${String(error)}`);
      });
      return (): void => {
        isCancelled = true;
      };
    }, []);
    // #endregion

    return {
      activeDate,
      appendMonsterLocal,
      availableDates,
      monsters,
      refreshMonsters,
      removeMonsterLocal,
      selectDate,
      updateMonsterLocal,
    };
  };
// #endregion

export default useMonsterStorage;
export type { UseMonsterStorageResult };
