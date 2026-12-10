/** 快捷键录制器属性 */
export interface HotkeyRecorderProps {
  /** 动作标签 */
  label: string;
  /** 当前绑定（空串表示未绑定） */
  value: string;
  /** 绑定变更回调（录制成功 / 清除） */
  onChange: (binding: string) => void;
}
