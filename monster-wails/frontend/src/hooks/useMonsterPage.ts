import {
  DEFAULT_MONSTER_TYPE,
  DELETE_SUCCESS_MESSAGE,
  type MonsterType,
  SELECT_DATE_MESSAGE_PREFIX,
  TIMER_CANCEL_MESSAGE,
  TIMER_PAUSE_MESSAGE,
  TIMER_RESUME_MESSAGE,
  TIMER_START_MESSAGE,
  ZERO,
} from "../configs";
import type { DishItem, FormValues, Monster, SummaryResult } from "../types/App";
import { useCallback, useEffect, useRef, useState } from "react";
import { Form, type TableProps } from "antd";
import type { SortOrder } from "antd/es/table/interface";
import {
  confirmTimedRecord,
  deleteMonster,
  getSummary,
  insertNoTimeRecord,
  setActiveDate,
  updateMonster,
} from "../services/wailsBridge";
import type { UseMonsterPageResult } from "./useMonsterPage.d";
import useInitialFormSnapshot from "./useInitialFormSnapshot";
import useMonsterHistory from "./useMonsterHistory";
import useMonsterStorage from "./useMonsterStorage";
import useMonsterTimer from "./useMonsterTimer";
import useSafeMessage from "./useSafeMessage";
import { toErrorMessage } from "../utils/error";

// #region 页面数据钩子
const useMonsterPage = (): UseMonsterPageResult => {
  // #region 状态、引用与回调
  const
    [form] = Form.useForm<FormValues>(),
    message = useSafeMessage(),
    monsterStorage = useMonsterStorage(),
    monsterTimer = useMonsterTimer(),
    monsterHistory = useMonsterHistory(),
    { activeDate, refreshMonsters, removeMonsterLocal } = monsterStorage,
    { refreshHistory } = monsterHistory,
    [editMonster, setEditMonster] = useState<Monster | null>(null),
    [editModalOpen, setEditModalOpen] = useState(false),
    [sortInfo, setSortInfo] = useState<{ columnKey: string; order: SortOrder } | null>(null),
    [summary, setSummary] = useState<SummaryResult | null>(null),
    watchedType = Form.useWatch("type", form),
    watchedName = Form.useWatch("name", form),
    watchedCount = Form.useWatch("count", form),
    prevTimerModeRef = useRef(monsterTimer.mode),
    /** 空函数：日期未就绪时的 effect 清理与桥接失败的静默兜底共用 */
    noopCleanup = (): void => {
      // 无需任何动作
    },
    handleCancelEdit = (): void => {
      setEditModalOpen(false);
      setEditMonster(null);
    },
    handleCancelRecord = async (): Promise<void> => {
      await monsterTimer.resetTimer();
      message.success(TIMER_CANCEL_MESSAGE);
    },
    /**
     * 应用记录结果：同步怪物列表、历史状态与计时器，并提示
     * @param result 记录结果
     * @param applyMonster 怪物列表同步方式（追加或替换）
     */
    applyRecordResult = async (
      result: Awaited<ReturnType<typeof confirmTimedRecord>>,
      applyMonster: (monster: Monster) => void
    ): Promise<void> => {
      applyMonster(result.monster);
      monsterHistory.applyHistoryState(result.history);
      await monsterTimer.refreshTimerState();
      message.success(result.message);
    },
    handleConfirmRecord = async (): Promise<void> => {
      const values = await form.validateFields().catch((): null => null);
      // 校验失败时 Ant Design 会自动展示错误提示
      if (!values) {
        return;
      }
      try {
        const result = await confirmTimedRecord(monsterStorage.activeDate, {
          count: values.count,
          isInCurrentWorld: values.isInCurrentWorld,
          name: values.name,
          type: values.type,
        });
        await applyRecordResult(result, monsterStorage.appendMonsterLocal);
      } catch (error) {
        message.error(toErrorMessage(error));
      }
    },
    handleInsertNoTimeRecord = async (): Promise<void> => {
      const values = await form.validateFields().catch((): null => null);
      // 校验失败时 Ant Design 会自动展示错误提示
      if (!values) {
        return;
      }
      try {
        const result = await insertNoTimeRecord(monsterStorage.activeDate, {
          count: values.count,
          isInCurrentWorld: values.isInCurrentWorld,
          name: values.name,
          type: values.type,
        });
        await applyRecordResult(result, monsterStorage.appendMonsterLocal);
      } catch (error) {
        message.error(toErrorMessage(error));
      }
    },
    handleDeleteMonster = useCallback(async (id: string): Promise<void> => {
      try {
        await deleteMonster(activeDate, id);
        removeMonsterLocal(id);
        message.success(DELETE_SUCCESS_MESSAGE);
      } catch (error) {
        message.error(toErrorMessage(error));
      }
    }, [activeDate, removeMonsterLocal, message]),
    handleEditMonster = useCallback((monster: Monster): void => {
      setEditMonster(monster);
      setEditModalOpen(true);
    }, []),
    handlePauseTimer = async (): Promise<void> => {
      await monsterTimer.pauseTimer();
      message.success(TIMER_PAUSE_MESSAGE);
    },
    handleResetTimer = async (): Promise<void> => {
      await monsterTimer.resetTimer();
      message.success(TIMER_CANCEL_MESSAGE);
    },
    handleResumeTimer = async (): Promise<void> => {
      await monsterTimer.resumeTimer();
      message.success(TIMER_RESUME_MESSAGE);
    },
    handleSelectDate = async (date: string): Promise<void> => {
      await monsterStorage.selectDate(date);
      message.success(`${SELECT_DATE_MESSAGE_PREFIX}${date}`);
    },
    /** 保存可点菜行字样与指定类型的可点菜配置（保留其他类型的可点菜项） */
    handleSaveDishConfig = async (rowTitle: string, monsterType: MonsterType, items: DishItem[]): Promise<void> => {
      const otherItems = monsterHistory.dishItems.filter((item) => item.type !== monsterType);
      await monsterHistory.saveDishConfig(rowTitle, [...otherItems, ...items]);
    },
    handleStartTimer = async (): Promise<void> => {
      // 状态守卫：仅空闲状态允许开始，避免快捷键已启动后再次点击清零计时
      if (monsterTimer.mode !== "idle") {
        return;
      }
      try {
        await form.validateFields();
      } catch {
        // 校验失败时 Ant Design 会自动展示错误提示
        return;
      }
      try {
        await monsterTimer.startTimer();
        message.success(TIMER_START_MESSAGE);
      } catch (error) {
        message.warning(toErrorMessage(error));
      }
    },
    handleTableChange: NonNullable<TableProps<Monster>["onChange"]> = (_pagination, _filters, sorter): void => {
      if (Array.isArray(sorter)) {
        setSortInfo(null);
        return;
      }
      setSortInfo({
        columnKey: sorter.columnKey as string,
        order: sorter.order ?? null,
      });
    },
    handleSubmitEdit = async (values: FormValues): Promise<void> => {
      if (!editMonster) {
        return;
      }
      try {
        const result = await updateMonster(monsterStorage.activeDate, editMonster.id, {
          count: values.count,
          isInCurrentWorld: values.isInCurrentWorld,
          name: values.name,
          type: values.type,
        });
        await applyRecordResult(result, monsterStorage.updateMonsterLocal);
        setEditModalOpen(false);
        setEditMonster(null);
      } catch (error) {
        message.error(toErrorMessage(error));
      }
    };
  // #endregion

  // #region 初始化表单：优先恢复上次持久化快照（切路由/重启不丢失），无快照时按级联默认值回填
  useInitialFormSnapshot(form, monsterHistory.historyLoading);
  // #endregion

  // #region 同步当前选中日期到 Go 侧（快捷键结束记录落库日期与界面一致）
  useEffect(() => {
    if (activeDate !== "") {
      setActiveDate(activeDate).catch(noopCleanup);
    }
  }, [activeDate]);
  // #endregion

  // #region 快捷键结束记录后即时刷新表格与历史（周期同步兜底之外的即时通道）
  useEffect(() => {
    const prevMode = prevTimerModeRef.current;
    prevTimerModeRef.current = monsterTimer.mode;
    if (prevMode !== "idle" && monsterTimer.mode === "idle" && activeDate !== "") {
      refreshMonsters(activeDate).catch(noopCleanup);
      refreshHistory().catch(noopCleanup);
    }
  }, [activeDate, monsterTimer.mode, refreshMonsters, refreshHistory]);
  // #endregion

  // #region 统计摘要：日期或表单联动字段变化时从 Go 侧重建
  useEffect(() => {
    if (activeDate === "") {
      return noopCleanup;
    }
    const
      formType: MonsterType = watchedType ?? DEFAULT_MONSTER_TYPE,
      formName: string = watchedName ?? "",
      formCount = Number(watchedCount) || ZERO;
    let isCancelled = false;
    getSummary(activeDate, {
      formCount,
      formName,
      formType,
    })
      .then((result) => {
        if (!isCancelled) {
          setSummary(result);
        }
      })
      .catch(noopCleanup);
    return (): void => {
      isCancelled = true;
    };
  }, [activeDate, monsterStorage.monsters, watchedType, watchedName, watchedCount]);
  // #endregion

  return {
    activeDate,
    availableDates: monsterStorage.availableDates,
    dishItems: monsterHistory.dishItems,
    dishRowTitle: monsterHistory.dishRowTitle,
    editModalOpen,
    editMonster,
    elapsedMs: monsterTimer.elapsedMs,
    form,
    formDefaults: monsterHistory.formDefaults,
    mode: monsterTimer.mode,
    monsters: monsterStorage.monsters,
    nameMonsterMap: monsterHistory.nameMonsterMap,
    nameOrder: monsterHistory.nameOrder,
    onCancelEdit: handleCancelEdit,
    onCancelRecord: handleCancelRecord,
    onConfirmRecord: handleConfirmRecord,
    onDeleteMonster: handleDeleteMonster,
    onEditMonster: handleEditMonster,
    onInsertNoTimeRecord: handleInsertNoTimeRecord,
    onPauseTimer: handlePauseTimer,
    onRemoveCount: monsterHistory.removeCount,
    onRemoveRecord: monsterHistory.removeMonsterRecord,
    onResetTimer: handleResetTimer,
    onResumeTimer: handleResumeTimer,
    onSaveDishConfig: handleSaveDishConfig,
    onSelectDate: handleSelectDate,
    onSetDefaultCount: monsterHistory.setDefaultCount,
    onSetDefaultName: monsterHistory.setDefaultName,
    onStartTimer: handleStartTimer,
    onSubmitEdit: handleSubmitEdit,
    onTableChange: handleTableChange,
    onUpdateCount: monsterHistory.updateCount,
    onUpdateRecord: monsterHistory.updateMonsterRecord,
    sortInfo,
    summary,
  };
};
// #endregion

export default useMonsterPage;
export type { UseMonsterPageResult };
