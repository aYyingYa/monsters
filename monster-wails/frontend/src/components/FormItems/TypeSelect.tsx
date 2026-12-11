import {
  FORM_DEFAULT_MONSTER_TYPE,
  MONSTER_TYPE_LABEL,
  MONSTER_TYPE_OPTIONS,
  type MonsterType,
} from "../../configs";
import { Form, Select } from "antd";
import React, { useCallback } from "react";
import type { FormValues } from "../../types/App";
import { cascadeOnTypeChange } from "../../services/wailsBridge";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { useWheelCycle } from "../../hooks/useWheelCycle";

// #region 常量、工具与组件

const
  /** 类型选项值列表（滚轮切换用） */
  TYPE_VALUES = MONSTER_TYPE_OPTIONS.map((option) => option.value),
  /**
   * 怪物类型下拉框（支持滚轮循环切换；切换类型后名称/数量级联切换：优先默认值，无默认值取最近使用值）
   * @returns 类型选择控件
   */
  TypeSelect: React.FC = () => {
  // #region 表单实例与级联切换逻辑
  const
    form = Form.useFormInstance<FormValues>(),
    message = useSafeMessage(),
    watchedType = Form.useWatch("type", form),
    currentType: MonsterType = watchedType ?? form.getFieldValue("type") ?? FORM_DEFAULT_MONSTER_TYPE,
    /**
     * 切换类型：名称/数量切换到该类型级联值（Go 侧计算）；本级被回填时 toast 提示
     * @param type 选中的怪物类型
     */
    handleTypeChange = useCallback((type: MonsterType): void => {
      cascadeOnTypeChange(type)
        .then((result) => {
          form.setFieldsValue({
            count: result.count,
            name: result.name,
          });
          if (result.toastText !== "") {
            message.success(result.toastText);
          }
        })
        .catch((): void => {
          // 级联失败时保留表单现状
        });
    }, [form, message]),
    /** 滚轮切换类型：先更新表单类型再触发级联 */
    handleWheelCycle = useCallback((nextValue: string): void => {
      const nextType = nextValue as MonsterType;
      form.setFieldsValue({ type: nextType });
      handleTypeChange(nextType);
    }, [form, handleTypeChange]),
    wheelRef = useWheelCycle<HTMLDivElement>({
      items: TYPE_VALUES,
      onCycle: handleWheelCycle,
      value: currentType,
    });
  // #endregion

  // #region 渲染
  return (
    <div className={styles.wheelField} ref={wheelRef}>
      <Form.Item
        initialValue={FORM_DEFAULT_MONSTER_TYPE}
        label={MONSTER_TYPE_LABEL}
        name="type"
        rules={[{ message: "请选择怪物类型", required: true }]}
      >
        <Select
          allowClear={false}
          onChange={handleTypeChange}
          options={MONSTER_TYPE_OPTIONS}
          suffix={null}
        />
      </Form.Item>
    </div>
  );
  // #endregion
  };
// #endregion

export default TypeSelect;
