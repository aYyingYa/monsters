import { Divider, Form } from "antd";
import { FormItems, MonsterCountSummary } from "../components";
import React from "react";
import DateFileSelect from "../components/DateFileSelect";
import DataTransferButtons from "../components/DataTransferButtons";
import MonsterEditModal from "../components/MonsterEditModal";
import MonsterTable from "../components/MonsterTable";
import useMonsterPage from "../hooks/useMonsterPage";
import styles from "./HomePage.module.less";
import { TRANSFER_KIND_CHUDI } from "../configs";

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
    defaultMonsterCount,
    editMonster,
    editModalOpen,
    elapsedMs,
    eliteMonsterCount,
    form,
    formDefaults,
    mode,
    monsters,
    nameMonsterMap,
    sortInfo,
    onCancelEdit,
    onCancelRecord,
    onConfirmRecord,
    onDeleteMonster,
    onEditMonster,
    onInsertNoTimeRecord,
    onPauseTimer,
    onRemoveCount,
    onRemoveRecord,
    onResumeTimer,
    onSelectDate,
    onSetDefaultCount,
    onSetDefaultName,
    onStartTimer,
    onSubmitEdit,
    onTableChange,
    onUpdateCount,
    onUpdateRecord,
  } = useMonsterPage();
  // #endregion

  // #region 渲染
  return (
    <div className={styles.home}>
      <MonsterCountSummary
          defaultMonsterCount={defaultMonsterCount}
          eliteMonsterCount={eliteMonsterCount}
          form={form}
          monsters={monsters}
        />
        <Form form={form} layout="vertical">
          <FormItems
            elapsedMs={elapsedMs}
            formDefaults={formDefaults}
            mode={mode}
            nameMonsterMap={nameMonsterMap}
            onCancelRecord={onCancelRecord}
            onConfirmRecord={onConfirmRecord}
            onInsertNoTimeRecord={onInsertNoTimeRecord}
            onPauseTimer={onPauseTimer}
            onRemoveCount={onRemoveCount}
            onRemoveRecord={onRemoveRecord}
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
