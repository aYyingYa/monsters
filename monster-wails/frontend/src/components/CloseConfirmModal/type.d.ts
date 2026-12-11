/** 关闭行为确认弹窗属性 */
export interface CloseConfirmModalProps {
  /** 是否显示弹窗 */
  open: boolean;
  /** 取消关闭回调 */
  onCancel: () => void;
}
