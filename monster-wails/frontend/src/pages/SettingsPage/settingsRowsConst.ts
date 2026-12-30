import type { HotkeyAction } from "../../types/settings";
import type { NotifySwitchField } from "./type";
import {
  SETTINGS_HOTKEY_PAUSE_LABEL,
  SETTINGS_HOTKEY_RESET_LABEL,
  SETTINGS_HOTKEY_START_LABEL,
  SETTINGS_HOTKEY_STOP_LABEL,
  SETTINGS_HOTKEY_TOGGLE_MAIN_LABEL,
  SETTINGS_HOTKEY_WORLD_LABEL,
  SETTINGS_NOTIFY_HOTKEY_LABEL,
  SETTINGS_NOTIFY_LIMIT_LABEL,
  SETTINGS_NOTIFY_TIMER_END_LABEL,
} from "../../configs";

// #region 设置页固定行配置（模块级常量，避免每次渲染重建）

/** 通知开关行配置 */
interface NotifySwitchRow {
  /** 字段名 */
  field: NotifySwitchField;
  /** 展示标签 */
  label: string;
}

/** 快捷键行配置 */
interface HotkeyRow {
  /** 动作标识 */
  action: HotkeyAction;
  /** 展示标签 */
  label: string;
}

export const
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
  ];

// #endregion
