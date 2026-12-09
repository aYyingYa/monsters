import { useCallback, useEffect, useState } from "react";
import {
  ensureDate,
  getGameDate,
  listDates,
  loadMonsters,
} from "../services/wailsBridge";
import { ZERO } from "../configs";
import type { Monster } from "../types/App";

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
      availableDates = [...monsterMap.keys()].sort(),
      monsters = monsterMap.get(activeDate) ?? [],
      /**
       * 切换日期文件（缓存未命中时从 Go 侧加载）
       * @param date 目标日期
       */
      selectDate = async (date: string): Promise<void> => {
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
      }, [activeDate]);
    // #endregion

    // #region 初始化：确保今日日期存在并加载全部日期文件
    useEffect(() => {
      let isCancelled = false;
      (async (): Promise<void> => {
        const
          { dates, today } = await loadInitialDates(),
          entries = await Promise.all(
            dates.map(async (date): Promise<[string, Monster[]]> => [date, await loadMonsters(date)])
          );
        if (!isCancelled) {
          setMonsterMap(new Map(entries));
          setActiveDate(today);
        }
      })().catch(() => {
        // 初始化失败时保持空状态，避免页面崩溃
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
      removeMonsterLocal,
      selectDate,
      updateMonsterLocal,
    };
  };
// #endregion

export default useMonsterStorage;
export type { UseMonsterStorageResult };
