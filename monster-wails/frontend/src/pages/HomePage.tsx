import { Divider, Form } from "antd";
import { FormItems, MonsterCountSummary } from "../components";
import DateFileSelect from "../components/DateFileSelect";
import DataTransferButtons from "../components/DataTransferButtons";
import MonsterEditModal from "../components/MonsterEditModal";
import MonsterTable from "../components/MonsterTable";
import React, { useEffect } from "react";
import useMonsterPage from "../hooks/useMonsterPage";
import styles from "./HomePage.module.less";
import { FORM_DEFAULT_MONSTER_TYPE, TRANSFER_KIND_CHUDI } from "../configs";
import type { FormValues } from "../types/App";
import { onWorldToggled, setTimerFormSnapshot } from "../services/wailsBridge";

// #region 锄地首页组件
/**
 * 锄地首页（怪物计数）
 * @returns 首页页面组件
 */
const HomePage: React.FC = () => {
  // #region 获取页面数据
  const {
    activeDate,
    availableDates,
    dishItems,
    dishRowTitle,
    editMonster,
    editModalOpen,
    elapsedMs,
    form,
    formDefaults,
    formReady,
    mode,
    monsters,
    nameMonsterMap,
    nameOrder,
    sortInfo,
    summary,
    onCancelEdit,
    onCancelRecord,
    onConfirmRecord,
    onDeleteMonster,
    onEditMonster,
    onInsertNoTimeRecord,
    onPauseTimer,
    onRemoveCount,
    onRemoveRecord,
    onResetTimer,
    onResumeTimer,
    onSaveDishConfig,
    onSelectDate,
    onSetDefaultCount,
    onSetDefaultName,
    onStartTimer,
    onSubmitEdit,
    onTableChange,
    onUpdateCount,
    onUpdateRecord,
  } = useMonsterPage(),
  // Form.useWatch 同时响应用户输入与级联 setFieldsValue（onValuesChange 不响应编程式回填）
  watchedType = Form.useWatch("type", form),
  watchedName = Form.useWatch("name", form),
  watchedCount = Form.useWatch("count", form),
  watchedIsInCurrentWorld = Form.useWatch("isInCurrentWorld", form);

  // 快捷键切换「是否在本世界」：Go 侧翻转后推送事件，此处同步回表单开关（setFieldValue 触发快照回推，值一致幂等）
  useEffect(() => onWorldToggled((isInWorld) => form.setFieldValue("isInCurrentWorld", isInWorld)), [form]);

  // 表单字段变化时同步快照到 Go 侧（浮窗展示与全局快捷键的数据源；须待初始快照恢复完成后再推送，避免空表单覆盖持久化快照）
  useEffect(() => {
    if (!formReady) {
      return;
    }
    const snapshot: FormValues = {
      count: watchedCount ?? "",
      isInCurrentWorld: watchedIsInCurrentWorld ?? false,
      name: watchedName ?? "",
      type: watchedType ?? FORM_DEFAULT_MONSTER_TYPE,
    };
    setTimerFormSnapshot(snapshot).catch((): void => {
      // 快照同步失败不阻塞表单交互
    });
  }, [formReady, watchedType, watchedName, watchedCount, watchedIsInCurrentWorld]);
  // #endregion

  // #region 渲染
  return (
    <div className={styles.home}>
      <MonsterCountSummary
        dishItems={dishItems}
        dishRowTitle={dishRowTitle}
        nameMonsterMap={nameMonsterMap}
        onSaveDishConfig={onSaveDishConfig}
        summary={summary}
      />
        <Form
          form={form}
          layout="vertical"
        >
          <FormItems
            elapsedMs={elapsedMs}
            formDefaults={formDefaults}
            mode={mode}
            nameMonsterMap={nameMonsterMap}
            nameOrder={nameOrder}
            onCancelRecord={onCancelRecord}
            onConfirmRecord={onConfirmRecord}
            onInsertNoTimeRecord={onInsertNoTimeRecord}
            onPauseTimer={onPauseTimer}
            onRemoveCount={onRemoveCount}
            onRemoveRecord={onRemoveRecord}
            onResetTimer={onResetTimer}
            onResumeTimer={onResumeTimer}
            onSetDefaultCount={onSetDefaultCount}
            onSetDefaultName={onSetDefaultName}
            onStartTimer={onStartTimer}
            onUpdateCount={onUpdateCount}
            onUpdateRecord={onUpdateRecord}
          />
        </Form>
        <Divider size="middle" />
        <div className={styles.toolbar}>
          <DateFileSelect
            activeDate={activeDate}
            availableDates={availableDates}
            onSelect={onSelectDate}
          />
          <DataTransferButtons kind={TRANSFER_KIND_CHUDI} />
        </div>
        <MonsterTable
          monsters={monsters}
          onDelete={onDeleteMonster}
          onEdit={onEditMonster}
          onTableChange={onTableChange}
          sortInfo={sortInfo}
        />
        <MonsterEditModal
          formDefaults={formDefaults}
          initialValues={editMonster}
          nameMonsterMap={nameMonsterMap}
          nameOrder={nameOrder}
          onCancel={onCancelEdit}
          onOk={onSubmitEdit}
          onRemoveCount={onRemoveCount}
          onRemoveRecord={onRemoveRecord}
          onSetDefaultCount={onSetDefaultCount}
          onSetDefaultName={onSetDefaultName}
          onUpdateCount={onUpdateCount}
          onUpdateRecord={onUpdateRecord}
          open={editModalOpen}
        />
    </div>
  );
  // #endregion
};
// #endregion

export default HomePage;