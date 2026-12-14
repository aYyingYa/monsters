import type { AppSettings, HotkeyAction, WindowModeInfo } from "../../types/settings";
import {
  EDIT_SUCCESS_MESSAGE,
  SETTINGS_FLOATING_CLICK_THROUGH_LABEL,
  SETTINGS_FLOATING_EXTRA,
  SETTINGS_FLOATING_LABEL,
  SETTINGS_FLOATING_RESET_SUCCESS,
  SETTINGS_FLOATING_RESET_TEXT,
  SETTINGS_HOTKEY_PAUSE_LABEL,
  SETTINGS_HOTKEY_RESET_LABEL,
  SETTINGS_HOTKEY_START_LABEL,
  SETTINGS_HOTKEY_STOP_LABEL,
  SETTINGS_HOTKEY_TOGGLE_MAIN_LABEL,
  SETTINGS_HOTKEY_WORLD_LABEL,
  SETTINGS_NOTIFY_DURATION_LABEL,
  SETTINGS_NOTIFY_HOTKEY_LABEL,
  SETTINGS_NOTIFY_LIMIT_LABEL,
  SETTINGS_NOTIFY_TIMER_END_LABEL,
  SETTINGS_PAGE_TITLE,
  SETTINGS_SECTION_HOTKEY,
  SETTINGS_SECTION_NOTIFY,
  SETTINGS_SECTION_WINDOW,
  SETTINGS_VERSION_PREFIX,
} from "../../configs";
import { Button, Card, Space, Spin, Switch, Typography } from "antd";
import CloseBehaviorCard from "./CloseBehaviorCard";
import DishSettingsCard from "./DishSettingsCard";
import React, { useEffect, useState } from "react";
import HotkeyRecorder from "./HotkeyRecorder";
import NotifyDurationRow from "./NotifyDurationRow";
import styles from "./index.module.less";
import UpdateSettingsCard from "./UpdateSettingsCard";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import {
  getSettings,
  getWindowMode,
  resetFloatingPosition,
  saveSettings,
  setFloatingClickThrough,
  setFloatingMode,
} from "../../services/wailsBridge";

// #region 页面常量（模块级）

/** 通知开关字段名（与 AppSettings 键一一对应） */
type NotifySwitchField = "notifyOnHotkey" | "notifyOnTimerEnd" | "notifyOnLimitReached";

/** 通知开关行配置 */
interface NotifySwitchRow {
  /** 字段名 */
  field: NotifySwitchField;
  /** 展示标签 */
  label: string;
}

/** 快捷键行动作配置 */
interface HotkeyRow {
  /** 动作标识 */
  action: HotkeyAction;
  /** 展示标签 */
  label: string;
}

// #region 设置页组件

/**
 * 设置页：全局快捷键录制、通知开关、浮窗模式
 * @returns 设置页组件
 */
const SettingsPage: React.FC = () => {
  const
    /** 设置加载失败提示 */
    SETTINGS_LOAD_FAILURE_MESSAGE = "设置加载失败，请重启应用重试",
    /** 通知开关行配置 */
    NOTIFY_SWITCH_ROWS: NotifySwitchRow[] = [
      { field: "notifyOnHotkey", label: SETTINGS_NOTIFY_HOTKEY_LABEL },
      { field: "notifyOnTimerEnd", label: SETTINGS_NOTIFY_TIMER_END_LABEL },
      { field: "notifyOnLimitReached", label: SETTINGS_NOTIFY_LIMIT_LABEL },
    ],
    /** 快捷键行配置 */
    HOTKEY_ROWS: HotkeyRow[] = [
      { action: "timerStart", label: SETTINGS_HOTKEY_START_LABEL },
      { action: "timerPauseResume", label: SETTINGS_HOTKEY_PAUSE_LABEL },
      { action: "timerStop", label: SETTINGS_HOTKEY_STOP_LABEL },
      { action: "timerReset", label: SETTINGS_HOTKEY_RESET_LABEL },
      { action: "toggleWorld", label: SETTINGS_HOTKEY_WORLD_LABEL },
      { action: "toggleMainWindow", label: SETTINGS_HOTKEY_TOGGLE_MAIN_LABEL },
    ],
    message = useSafeMessage(),
    /** 当前设置（null 表示加载中） */
    [settings, setSettings] = useState<AppSettings | null>(null),
    /** 窗口模式信息（版本号展示） */
    [windowMode, setWindowMode] = useState<WindowModeInfo | null>(null),
    /** 保存设置并应用（快捷键变更即时重注册） */
    saveAndApply = async (next: AppSettings): Promise<void> => {
      try {
        setSettings(await saveSettings(next));
        message.success(EDIT_SUCCESS_MESSAGE);
      } catch (error) {
        message.warning(toErrorMessage(error));
      }
    },
    /** 快捷键绑定变更 */
    handleHotkeyChange = (action: HotkeyAction, binding: string): void => {
      if (settings === null) {
        return;
      }
      const hotkeys = { ...settings.hotkeys, [action]: binding };
      saveAndApply({ ...settings, hotkeys }).catch((): void => {
        // 保存异常已在 saveAndApply 内统一提示
      });
    },
    /** 通知开关变更 */
    handleNotifySwitchChange = (field: NotifySwitchField, checked: boolean): void => {
      if (settings === null) {
        return;
      }
      saveAndApply({ ...settings, [field]: checked }).catch((): void => {
        // 保存异常已在 saveAndApply 内统一提示
      });
    },
    /** 浮窗模式切换（Go 侧直接拉起或关闭独立浮窗子窗口） */
    handleFloatingChange = (checked: boolean): void => {
      setFloatingMode(checked)
        .then((result) => {
          setSettings((prev) => {
            if (prev === null) {
              return prev;
            }
            return { ...prev, floatingMode: checked };
          });
          message.info(result);
        })
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    },
    /** 浮窗鼠标穿透切换 */
    handleClickThroughChange = (checked: boolean): void => {
      setFloatingClickThrough(checked)
        .then(setSettings)
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    },
    /** 重置浮窗位置为屏幕居中 */
    handleResetFloatingPosition = (): void => {
      resetFloatingPosition()
        .then(() => {
          message.success(SETTINGS_FLOATING_RESET_SUCCESS);
        })
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    };

  // #region 初始化加载设置与窗口模式
  useEffect(() => {
    let cancelled = false;
    (async (): Promise<void> => {
      const [loaded, mode] = [await getSettings(), await getWindowMode()];
      if (!cancelled) {
        setSettings(loaded);
        setWindowMode(mode);
      }
    })().catch((): void => {
      if (!cancelled) {
        message.error(SETTINGS_LOAD_FAILURE_MESSAGE);
      }
    });
    return (): void => {
      cancelled = true;
    };
  }, [message]);
  // #endregion

  // #region 渲染
  if (settings === null) {
    return (
      <div className={styles.loadingWrap}>
        <Spin />
      </div>
    );
  }
  return (
    <div className={styles.settings}>
      <Typography.Title
        className={styles.title}
        level={3}
      >
        {SETTINGS_PAGE_TITLE}
      </Typography.Title>
      <Space
        direction="vertical"
        style={{ width: "100%" }}
      >
        <Card
          size="small"
          title={SETTINGS_SECTION_HOTKEY}
        >
          {HOTKEY_ROWS.map((row) => (
            <HotkeyRecorder
              key={row.action}
              label={row.label}
              onChange={(binding) => {
                handleHotkeyChange(row.action, binding);
              }}
              value={settings.hotkeys[row.action] ?? ""}
            />
          ))}
        </Card>
        <Card
          size="small"
          title={SETTINGS_SECTION_NOTIFY}
        >
          {NOTIFY_SWITCH_ROWS.map((row) => (
            <div
              className={styles.switchRow}
              key={row.field}
            >
              <span>{row.label}</span>
              <Switch
                checked={settings[row.field]}
                onChange={(checked) => {
                  handleNotifySwitchChange(row.field, checked);
                }}
              />
            </div>
          ))}
          <NotifyDurationRow
            label={SETTINGS_NOTIFY_DURATION_LABEL}
            onSave={(durationMs) => {
              saveAndApply({ ...settings, notifyDurationMs: durationMs }).catch((): void => {
                // 保存异常已在 saveAndApply 内统一提示
              });
            }}
            value={settings.notifyDurationMs}
          />
        </Card>
        <CloseBehaviorCard
          onSave={saveAndApply}
          settings={settings}
        />
        <DishSettingsCard />
        <Card
          size="small"
          title={SETTINGS_SECTION_WINDOW}
        >
          <div className={styles.switchRow}>
            <span>{SETTINGS_FLOATING_LABEL}</span>
            <Switch
              checked={settings.floatingMode}
              onChange={(checked) => {
                handleFloatingChange(checked);
              }}
            />
          </div>
          <div className={styles.switchRow}>
            <span>{SETTINGS_FLOATING_CLICK_THROUGH_LABEL}</span>
            <Switch
              checked={settings.floatingClickThrough}
              disabled={!settings.floatingMode}
              onChange={(checked) => {
                handleClickThroughChange(checked);
              }}
            />
          </div>
          <div className={styles.switchRow}>
            <Button
              disabled={!settings.floatingMode}
              onClick={handleResetFloatingPosition}
              size="small"
            >
              {SETTINGS_FLOATING_RESET_TEXT}
            </Button>
          </div>
          <Typography.Text type="secondary">{SETTINGS_FLOATING_EXTRA}</Typography.Text>
        </Card>
        <UpdateSettingsCard
          onSave={saveAndApply}
          settings={settings}
          version={windowMode?.version ?? ""}
        />
        <Typography.Text
          className={styles.version}
          type="secondary"
        >
          {SETTINGS_VERSION_PREFIX}
          {windowMode?.version ?? ""}
        </Typography.Text>
      </Space>
    </div>
  );
  // #endregion
};

// #endregion

export default SettingsPage;
