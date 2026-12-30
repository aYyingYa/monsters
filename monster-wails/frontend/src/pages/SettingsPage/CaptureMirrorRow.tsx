import type { CaptureMirrorRowProps } from "./type";
import { SETTINGS_FLOATING_CAPTURE_MIRROR_LABEL } from "../../configs";
import { Switch } from "antd";
import React from "react";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import { setFloatingCaptureMirror } from "../../services/wailsBridge";

// #region 采集镜像窗开关行

/**
 * 采集镜像窗开关行：独立于浮窗模式，开启后由主进程拉起离屏不可见镜像子进程供 GameCast 句柄采集
 * @param props 组件属性
 * @returns 采集镜像窗开关行
 */
const CaptureMirrorRow: React.FC<CaptureMirrorRowProps> = (props) => {
  const
    { checked, onSaved } = props,
    message = useSafeMessage(),
    /** 开关变更：调用 Go 绑定持久化并立即启停镜像子进程，失败仅提示不更新状态 */
    handleChange = (enabled: boolean): void => {
      setFloatingCaptureMirror(enabled)
        .then(onSaved)
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    };

  return (
    <div className={styles.switchRow}>
      <span>{SETTINGS_FLOATING_CAPTURE_MIRROR_LABEL}</span>
      <Switch
        checked={checked}
        onChange={(enabled) => {
          handleChange(enabled);
        }}
      />
    </div>
  );
};

// #endregion

export default CaptureMirrorRow;
