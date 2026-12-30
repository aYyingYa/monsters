/** 快捷键录制器属性 */
export interface HotkeyRecorderProps {
  /** 动作标签 */
  label: string;
  /** 当前绑定（空串表示未绑定） */
  value: string;
  /** 绑定变更回调（录制成功 / 清除） */
  onChange: (binding: string) => void;
}

import type { AppSettings } from "../../types/settings";

/** 关闭行为设置卡片属性 */
export interface CloseBehaviorCardProps {
  /** 当前应用设置 */
  settings: AppSettings;
  /** 保存设置回调 */
  onSave: (next: AppSettings) => Promise<void>;
}

/** 通知显示时长配置行属性 */
export interface NotifyDurationRowProps {
  /** 展示标签 */
  label: string;
  /** 当前通知显示时长（毫秒） */
  value: number;
  /** 合法时长提交回调 */
  onSave: (durationMs: number) => void;
}

/** 关于与更新设置卡片属性 */
export interface UpdateSettingsCardProps {
  /** 当前应用设置 */
  settings: AppSettings;
  /** 当前应用版本号 */
  version: string;
  /** 保存设置回调 */
  onSave: (next: AppSettings) => Promise<void>;
}

/** 通知开关字段名（与 AppSettings 键一一对应） */
export type NotifySwitchField = "notifyOnHotkey" | "notifyOnTimerEnd" | "notifyOnLimitReached";

/** 采集镜像窗开关行属性 */
export interface CaptureMirrorRowProps {
  /** 当前是否开启采集镜像窗 */
  checked: boolean;
  /** 保存成功后的设置更新回调 */
  onSaved: (next: AppSettings) => void;
}

/** 采集镜像绿幕底色开关行属性 */
export interface CaptureMirrorGreenScreenRowProps {
  /** 当前是否开启绿幕底色 */
  checked: boolean;
  /** 保存成功后的设置更新回调 */
  onSaved: (next: AppSettings) => void;
}
