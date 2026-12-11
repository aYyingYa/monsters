import { useCallback, useEffect, useState } from "react";
import {
  removeCount as bridgeRemoveCount,
  removeMonsterRecord as bridgeRemoveMonsterRecord,
  saveDishConfig as bridgeSaveDishConfig,
  setDefaultCount as bridgeSetDefaultCount,
  setDefaultName as bridgeSetDefaultName,
  updateCount as bridgeUpdateCount,
  updateMonsterRecord as bridgeUpdateMonsterRecord,
  loadHistory,
} from "../services/wailsBridge";
import type {
  DishItem,
  FormDefaults,
  HistoryState,
  NameMonsterMap,
} from "../types/App";
import { DATA_SYNC_INTERVAL, DEFAULT_DISH_ROW_TITLE, type MonsterType } from "../configs";

// #region 类型定义
/**
 * 怪物历史 Hook 返回结果
 */
interface UseMonsterHistoryResult {
  /**
   * 可点菜配置列表
   */
  dishItems: DishItem[];
  /**
   * 可点菜行前缀字样
   */
  dishRowTitle: string;
  /**
   * 保存可点菜行字样与配置列表
   * @param rowTitle 可点菜行前缀字样
   * @param items 可点菜配置列表
   */
  saveDishConfig: (rowTitle: string, items: DishItem[]) => Promise<void>;
  /**
   * 表单级联默认值配置
   */
  formDefaults: FormDefaults;
  /**
   * 历史记录是否正在初始化加载
   */
  historyLoading: boolean;
  /**
   * 名称到怪物属性的映射
   */
  nameMonsterMap: NameMonsterMap;
  /**
   * 名称键序（即最近使用顺序）
   */
  nameOrder: string[];
  /**
   * 应用最新历史状态（记录类操作由 Go 侧返回最新历史）
   * @param state 最新历史状态
   */
  applyHistoryState: (state: HistoryState) => void;
  /**
   * 设置指定类型的默认怪物名称
   * @param type 怪物类型
   * @param name 默认怪物名称
   */
  setDefaultName: (type: MonsterType, name: string) => Promise<void>;
  /**
   * 设置指定名称的默认怪物数量
   * @param name 怪物名称
   * @param count 默认怪物数量
   */
  setDefaultCount: (name: string, count: string) => Promise<void>;
  /**
   * 更新名称记录（支持改名与数量列表整体替换，类型沿用原记录）
   * @param oldName 原名称
   * @param name 新名称
   * @param counts 新数量历史列表
   */
  updateMonsterRecord: (oldName: string, name: string, counts: string[]) => Promise<void>;
  /**
   * 删除名称记录（连带其数量历史）
   * @param name 怪物名称
   */
  removeMonsterRecord: (name: string) => Promise<void>;
  /**
   * 更新指定名称的某个数量项
   * @param name 怪物名称
   * @param oldCount 原数量
   * @param newCount 新数量
   */
  updateCount: (name: string, oldCount: string, newCount: string) => Promise<void>;
  /**
   * 删除指定名称的某个数量项
   * @param name 怪物名称
   * @param count 待删除的数量
   */
  removeCount: (name: string, count: string) => Promise<void>;
  /**
   * 从 Go 侧重新拉取历史状态（快捷键落库后同步级联默认值）
   */
  refreshHistory: () => Promise<void>;
}
// #endregion

// #region 常量与 Hook 实现
const
  /** 空历史状态（初始化前占位） */
  EMPTY_HISTORY_STATE: HistoryState = {
    dishItems: [],
    dishRowTitle: DEFAULT_DISH_ROW_TITLE,
    formDefaults: { countByName: {}, nameByType: {} },
    nameMonsterMap: {},
    nameOrder: [],
  },
  /**
   * 归一化 Go 侧返回的历史状态（nil 切片/映射序列化为 null 时回退为空集合，防止组件调用 filter/map 崩溃）
   * @param state 原始历史状态
   * @returns 归一化后的历史状态
   */
  normalizeHistoryState = (state: HistoryState): HistoryState => ({
    dishItems: state.dishItems ?? [],
    dishRowTitle: state.dishRowTitle || DEFAULT_DISH_ROW_TITLE,
    formDefaults: {
      countByName: state.formDefaults?.countByName ?? {},
      nameByType: state.formDefaults?.nameByType ?? {},
    },
    nameMonsterMap: state.nameMonsterMap ?? {},
    nameOrder: state.nameOrder ?? [],
  }),
  /**
   * 怪物名称与属性历史记录 Hook（持久化与变换规则在 Go 侧，本 Hook 维护前端镜像）
   * @returns 历史记录状态与操作
   */
  useMonsterHistory = (): UseMonsterHistoryResult => {
    // #region 状态与变更应用
    const
      [historyState, setHistoryState] = useState<HistoryState>(EMPTY_HISTORY_STATE),
      [historyLoading, setHistoryLoading] = useState(true),
      /**
       * 应用最新历史状态
       * @param state 最新历史状态
       */
      applyHistoryState = (state: HistoryState): void => {
        setHistoryState(normalizeHistoryState(state));
      },
      /**
       * 保存可点菜行字样与配置列表
       * @param rowTitle 可点菜行前缀字样
       * @param items 可点菜配置列表
       */
      saveDishConfig = async (rowTitle: string, items: DishItem[]): Promise<void> => {
        applyHistoryState(await bridgeSaveDishConfig(rowTitle, items));
      },
      /**
       * 设置指定类型的默认怪物名称
       * @param type 怪物类型
       * @param name 默认怪物名称
       */
      setDefaultName = async (type: MonsterType, name: string): Promise<void> => {
        applyHistoryState(await bridgeSetDefaultName(type, name));
      },
      /**
       * 设置指定名称的默认怪物数量
       * @param name 怪物名称
       * @param count 默认怪物数量
       */
      setDefaultCount = async (name: string, count: string): Promise<void> => {
        applyHistoryState(await bridgeSetDefaultCount(name, count));
      },
      /**
       * 更新名称记录
       * @param oldName 原名称
       * @param name 新名称
       * @param counts 新数量历史列表
       */
      updateMonsterRecord = async (oldName: string, name: string, counts: string[]): Promise<void> => {
        applyHistoryState(await bridgeUpdateMonsterRecord(oldName, name, counts));
      },
      /**
       * 删除名称记录
       * @param name 怪物名称
       */
      removeMonsterRecord = async (name: string): Promise<void> => {
        applyHistoryState(await bridgeRemoveMonsterRecord(name));
      },
      /**
       * 更新指定名称的某个数量项
       * @param name 怪物名称
       * @param oldCount 原数量
       * @param newCount 新数量
       */
      updateCount = async (name: string, oldCount: string, newCount: string): Promise<void> => {
        applyHistoryState(await bridgeUpdateCount(name, oldCount, newCount));
      },
      /**
       * 删除指定名称的某个数量项
       * @param name 怪物名称
       * @param count 待删除的数量
       */
      removeCount = async (name: string, count: string): Promise<void> => {
        applyHistoryState(await bridgeRemoveCount(name, count));
      },
      /**
       * 从 Go 侧重新拉取历史状态（快捷键落库后同步级联默认值）
       */
      refreshHistory = useCallback(async (): Promise<void> => {
        setHistoryState(normalizeHistoryState(await loadHistory()));
      }, []);
    // #endregion

    // #region 初始化加载与周期同步
    useEffect(() => {
      let isCancelled = false;
      (async (): Promise<void> => {
        const state = await loadHistory();
        if (!isCancelled) {
          setHistoryState(normalizeHistoryState(state));
          setHistoryLoading(false);
        }
      })().catch((): void => {
        // 加载失败时保持空状态，避免页面崩溃
        if (!isCancelled) {
          setHistoryLoading(false);
        }
      });
      const syncId = window.setInterval(() => {
        refreshHistory().catch((): void => {
          // 拉取失败等待下次同步
        });
      }, DATA_SYNC_INTERVAL);
      return (): void => {
        isCancelled = true;
        window.clearInterval(syncId);
      };
    }, [refreshHistory]);
    // #endregion

    return {
      applyHistoryState,
      dishItems: historyState.dishItems,
      dishRowTitle: historyState.dishRowTitle,
      formDefaults: historyState.formDefaults,
      historyLoading,
      nameMonsterMap: historyState.nameMonsterMap,
      nameOrder: historyState.nameOrder,
      refreshHistory,
      removeCount,
      removeMonsterRecord,
      saveDishConfig,
      setDefaultCount,
      setDefaultName,
      updateCount,
      updateMonsterRecord,
    };
  };
// #endregion

export default useMonsterHistory;
export type { UseMonsterHistoryResult };
