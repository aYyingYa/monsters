import {
  MANUAL_UPDATE_CHECK_EVENT,
  SETTINGS_AUTO_CHECK_UPDATE_LABEL,
  SETTINGS_CHECK_UPDATE_BUTTON,
  SETTINGS_SECTION_UPDATE,
  SETTINGS_UPDATE_EXTRA,
  UPDATE_UP_TO_DATE_MESSAGE,
} from "../../configs";
import { Button, Card, Switch, Typography } from "antd";
import React, { useState } from "react";
import type { UpdateSettingsCardProps } from "./type";
import type { UpdateInfo } from "../../types/App";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { checkForUpdate } from "../../services/wailsBridge";
import { toErrorMessage } from "../../utils/error";

// #region 关于与更新设置卡片

/**
 * 关于与更新设置卡片：配置启动自动检查开关，支持手动检查更新并弹出更新提示框
 * @param props 组件属性
 * @returns 关于与更新卡片
 */
const UpdateSettingsCard: React.FC<UpdateSettingsCardProps> = (props) => {
  const
    { settings, version, onSave } = props,
    message = useSafeMessage(),
    [checking, setChecking] = useState(false),
    handleAutoCheckChange = (checked: boolean): void => {
      onSave({ ...settings, autoCheckUpdate: checked }).catch((): void => {
        // 保存异常已在父组件 saveAndApply 内统一提示
      });
    },
    handleManualCheck = async (): Promise<void> => {
      setChecking(true);
      try {
        const info: UpdateInfo = await checkForUpdate(true);
        if (info.hasUpdate) {
          window.dispatchEvent(new CustomEvent<UpdateInfo>(MANUAL_UPDATE_CHECK_EVENT, { detail: info }));
        } else {
          message.success(UPDATE_UP_TO_DATE_MESSAGE);
        }
      } catch (error) {
        message.warning(toErrorMessage(error));
      } finally {
        setChecking(false);
      }
    };

  return (
    <Card
      size="small"
      title={SETTINGS_SECTION_UPDATE}
    >
      <div className={styles.switchRow}>
        <span>{SETTINGS_AUTO_CHECK_UPDATE_LABEL}</span>
        <Switch
          checked={settings.autoCheckUpdate}
          onChange={handleAutoCheckChange}
        />
      </div>
      <div className={styles.switchRow}>
        <span>当前版本：v{version}</span>
        <Button
          loading={checking}
          onClick={() => {
            handleManualCheck().catch((): void => {
              // 异常已在 handleManualCheck 内提示
            });
          }}
          size="small"
        >
          {SETTINGS_CHECK_UPDATE_BUTTON}
        </Button>
      </div>
      <Typography.Text type="secondary">{SETTINGS_UPDATE_EXTRA}</Typography.Text>
    </Card>
  );
};

// #endregion

export default UpdateSettingsCard;
