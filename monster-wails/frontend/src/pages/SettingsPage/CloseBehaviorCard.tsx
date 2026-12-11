import type { CloseBehaviorCardProps } from "./type";
import type { CloseAction } from "../../types/settings";
import {
  CLOSE_ACTION_OPTIONS,
  SETTINGS_CLOSE_ACTION_LABEL,
  SETTINGS_CLOSE_EXTRA,
  SETTINGS_CLOSE_REMEMBER_LABEL,
  SETTINGS_SECTION_CLOSE,
} from "../../configs";
import { Card, Radio, Switch, Typography } from "antd";
import React from "react";
import styles from "./index.module.less";

// #region 关闭行为设置卡片

/**
 * 关闭行为设置卡片：配置主窗口关闭按钮行为（隐藏至托盘 / 直接关闭）与是否记住选择
 * @param props 组件属性
 * @returns 关闭行为卡片
 */
const CloseBehaviorCard: React.FC<CloseBehaviorCardProps> = (props) => {
  const
    { settings, onSave } = props,
    handleActionChange = (action: CloseAction): void => {
      onSave({ ...settings, closeAction: action }).catch((): void => {
        // 保存异常已在父组件 saveAndApply 内统一提示
      });
    },
    handleRememberChange = (checked: boolean): void => {
      onSave({ ...settings, rememberCloseAction: checked }).catch((): void => {
        // 保存异常已在父组件 saveAndApply 内统一提示
      });
    };

  return (
    <Card
      size="small"
      title={SETTINGS_SECTION_CLOSE}
    >
      <div className={styles.switchRow}>
        <span>{SETTINGS_CLOSE_ACTION_LABEL}</span>
        <Radio.Group
          onChange={(event) => {
            handleActionChange(event.target.value as CloseAction);
          }}
          options={CLOSE_ACTION_OPTIONS}
          optionType="button"
          size="small"
          value={settings.closeAction}
        />
      </div>
      <div className={styles.switchRow}>
        <span>{SETTINGS_CLOSE_REMEMBER_LABEL}</span>
        <Switch
          checked={settings.rememberCloseAction}
          onChange={handleRememberChange}
        />
      </div>
      <Typography.Text type="secondary">{SETTINGS_CLOSE_EXTRA}</Typography.Text>
    </Card>
  );
};

// #endregion

export default CloseBehaviorCard;
