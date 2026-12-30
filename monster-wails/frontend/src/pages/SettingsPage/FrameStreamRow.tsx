import type { FrameStreamRowProps } from "./type";
import { SETTINGS_FRAME_STREAM_LABEL } from "../../configs";
import { Switch } from "antd";
import React from "react";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import { setFrameStreamEnabled } from "../../services/wailsBridge";

// #region 应用帧直出开关行

/**
 * 应用帧直出开关行：独立于浮窗模式，开启后由主进程前端渲染透明 RGBA 帧写入共享内存供 GameCast 采集
 * @param props 组件属性
 * @returns 应用帧直出开关行
 */
const FrameStreamRow: React.FC<FrameStreamRowProps> = (props) => {
  const
    { checked, onSaved } = props,
    message = useSafeMessage(),
    /** 开关变更：调用 Go 绑定持久化应用帧直出开关，失败仅提示不更新状态 */
    handleChange = (enabled: boolean): void => {
      setFrameStreamEnabled(enabled)
        .then(onSaved)
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    };

  return (
    <div className={styles.switchRow}>
      <span>{SETTINGS_FRAME_STREAM_LABEL}</span>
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

export default FrameStreamRow;
