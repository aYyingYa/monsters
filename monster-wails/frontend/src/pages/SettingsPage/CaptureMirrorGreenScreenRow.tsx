import type { CaptureMirrorGreenScreenRowProps } from "./type";
import { SETTINGS_FLOATING_CAPTURE_MIRROR_GREEN_LABEL } from "../../configs";
import { Switch } from "antd";
import React from "react";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import { setFloatingCaptureMirrorGreenScreen } from "../../services/wailsBridge";

// #region 采集镜像绿幕底色开关行

/**
 * 采集镜像绿幕底色开关行：只改离屏镜像前端 CSS 背景色为纯绿 #00FF00，供 GameCast 绿幕精细抠图使用
 * @param props 组件属性
 * @returns 采集镜像绿幕底色开关行
 */
const CaptureMirrorGreenScreenRow: React.FC<CaptureMirrorGreenScreenRowProps> = (props) => {
  const
    { checked, onSaved } = props,
    message = useSafeMessage(),
    /** 开关变更：调用 Go 绑定持久化，镜像子进程 500ms 内同步切换背景，失败仅提示不更新状态 */
    handleChange = (enabled: boolean): void => {
      setFloatingCaptureMirrorGreenScreen(enabled)
        .then(onSaved)
        .catch((error: unknown) => {
          message.warning(toErrorMessage(error));
        });
    };

  return (
    <div
      className={styles.switchRow}
      title="开启后离屏采集镜像背景切为纯绿 #00FF00（仅采集时可见于离屏，不在屏幕显示）。搭配 GameCast「绿幕精细抠图」可完整保留黑描边、去绿边且边缘平滑，不破坏采集门控。"
    >
      <span>{SETTINGS_FLOATING_CAPTURE_MIRROR_GREEN_LABEL}</span>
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

export default CaptureMirrorGreenScreenRow;
