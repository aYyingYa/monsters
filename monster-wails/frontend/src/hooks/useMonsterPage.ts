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
import type {
  FormValues,
  Monster,
  SummaryResult,
  TimerMode,
} from "../types/App";
import { useCallback, useEffect, useRef, useState } from "react";
import { Form, type TableProps } from "antd";
import type { SortOrder } from "antd/es/table/interface";
import type { FormInstance } from "antd/es/form";
import {
  cascadeOnTypeChange,
  confirmTimedRecord,
  deleteMonster,
  getSummary,
  insertNoTimeRecord,
  updateMonster,
} from "../services/wailsBridge";
import useMonsterHistory from "./useMonsterHistory";
import useMonsterStorage from "./useMonsterStorage";
import useMonsterTimer from "./useMonsterTimer";
import useSafeMessage from "./useSafeMessage";
import { toErrorMessage } from "../utils/error";

// #region 类型定义
interface UseMonsterPageResult {
  activeDate: string;
  availableDates: string[];
  editMonster: Monster | null;
  editModalOpen: boolean;
  elapsedMs: number;
  form: FormInstance<FormValues>;
  formDefaults: ReturnType<typeof useMonsterHistory>["formDefaults"];
  mode: TimerMode;
  monsters: Monster[];
  nameMonsterMap: ReturnType<typeof useMonsterHistory>["nameMonsterMap"];
  nameOrder: string[];
  sortInfo: { columnKey: string; order: SortOrder } | null;
  summary: SummaryResult | null;
  onCancelEdit: () => void;
  onCancelRecord: () => Promise<void>;
  onConfirmRecord: () => Promise<void>;
  onDeleteMonster: (id: string) => Promise<void>;
  onEditMonster: (monster: Monster) => void;
  onInsertNoTimeRecord: () => Promise<void>;
  onPauseTimer: () => Promise<void>;
  onRemoveCount: (name: string, count: string) => Promise<void>;
  onRemoveRecord: (name: string) => Promise<void>;
  onResumeTimer: () => Promise<void>;
  onSelectDate: (date: string) => Promise<void>;
  onSetDefaultCount: (name: string, count: string) => Promise<void>;
  onSetDefaultName: (type: MonsterType, name: string) => Promise<void>;
  onStartTimer: () => Promise<void>;
  onTableChange: TableProps<Monster>["onChange"];
  onSubmitEdit: (values: FormValues) => Promise<void>;
  onUpdateCount: (name: string, oldCount: string, newCount: string) => Promise<void>;
  onUpdateRecord: (oldName: string, name: string, counts: string[]) => Promise<void>;
}
// #endregion

// #region 页面数据钩子
const useMonsterPage = (): UseMonsterPageResult => {
  // #region 状态、引用与回调
  const
    [form] = Form.useForm<FormValues>(),
    message = useSafeMessage(),
    monsterStorage = useMonsterStorage(),
    monsterTimer = useMonsterTimer(),
    monsterHistory = useMonsterHistory(),
    { activeDate, removeMonsterLocal } = monsterStorage,
    [editMonster, setEditMonster] = useState<Monster | null>(null),
    [editModalOpen, setEditModalOpen] = useState(false),
    [sortInfo, setSortInfo] = useState<{ columnKey: string; order: SortOrder } | null>(null),
    [summary, setSummary] = useState<SummaryResult | null>(null),
    watchedType = Form.useWatch("type", form),
    watchedName = Form.useWatch("name", form),
    watchedCount = Form.useWatch("count", form),
    formCascadeInitializedRef = useRef(false),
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
    handleResumeTimer = async (): Promise<void> => {
      await monsterTimer.resumeTimer();
      message.success(TIMER_RESUME_MESSAGE);
    },
    handleSelectDate = async (date: string): Promise<void> => {
      await monsterStorage.selectDate(date);
      message.success(`${SELECT_DATE_MESSAGE_PREFIX}${date}`);
    },
    handleStartTimer = async (): Promise<void> => {
      try {
        await form.validateFields();
      } catch {
        // 校验失败时 Ant Design 会自动展示错误提示
        return;
      }
      await monsterTimer.startTimer();
      message.success(TIMER_START_MESSAGE);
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

  // #region 初始化级联：历史加载完成后按级联值回填名称与数量（仅执行一次，静默不提示）
  useEffect(() => {
    if (monsterHistory.historyLoading || formCascadeInitializedRef.current) {
      return;
    }
    formCascadeInitializedRef.current = true;
    const currentType: MonsterType = form.getFieldValue("type") ?? DEFAULT_MONSTER_TYPE;
    cascadeOnTypeChange(currentType)
      .then((result) => {
        form.setFieldsValue({
          count: result.count,
          name: result.name,
        });
      })
      .catch(noopCleanup);
  }, [form, monsterHistory.historyLoading]);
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
    onResumeTimer: handleResumeTimer,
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
