import {
  FORM_DEFAULT_MONSTER_TYPE,
  MONSTER_TYPE_LABEL,
  MONSTER_TYPE_OPTIONS,
  type MonsterType,
} from "../../configs";
import { Form, Select } from "antd";
import React from "react";
import type { FormValues } from "../../types/App";
import { cascadeOnTypeChange } from "../../services/wailsBridge";
import useSafeMessage from "../../hooks/useSafeMessage";

// #region 常量、工具与组件
const
  /**
   * 怪物类型下拉框（切换类型后名称/数量级联切换：级联规则在 Go 侧，优先默认值，无默认值取最近使用值）
   * @returns 类型选择控件
   */
  TypeSelect: React.FC = () => {
  // #region 表单实例与级联切换逻辑
  const
    form = Form.useFormInstance<FormValues>(),
    message = useSafeMessage(),
    /**
     * 切换类型：名称/数量切换到该类型级联值（Go 侧计算）；本级被回填时 toast 提示
     * @param type 选中的怪物类型
     */
    handleTypeChange = (type: MonsterType): void => {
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
    };
  // #endregion

  // #region 渲染
  return (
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
  );
  // #endregion
  };
// #endregion

export default TypeSelect;
