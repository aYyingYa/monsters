/** 快捷键录制器属性 */
export interface HotkeyRecorderProps {
  /** 动作标签 */
  label: string;
  /** 当前绑定（空串表示未绑定） */
  value: string;
  /** 绑定变更回调（录制成功 / 清除） */
  onChange: (binding: string) => void;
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
