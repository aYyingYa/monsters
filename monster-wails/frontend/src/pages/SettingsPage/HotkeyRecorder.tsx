import type { HotkeyRecorderProps } from "./type";
import { SETTINGS_HOTKEY_CLEAR_TITLE, SETTINGS_HOTKEY_RECORDING_TEXT, SETTINGS_HOTKEY_RECORD_TEXT } from "../../configs";
import { Button } from "antd";
import React, { useEffect, useState } from "react";
import { comboFromKeyboardEvent } from "../../utils/hotkeyFormat";
import styles from "./index.module.less";

// #region 录制器组件

/**
 * 快捷键录制器：点击进入录制态捕获下一次按键组合，Escape 取消，右键清除绑定
 * @param props 组件属性
 * @returns 录制器控件
 */
const HotkeyRecorder: React.FC<HotkeyRecorderProps> = (props) => {
  const
    /** 空清理函数：非录制状态无需监听按键 */
    noopCleanup = (): void => {
      // 非录制状态无需清理
    },
    { label, value, onChange } = props,
    /** 录制中状态 */
    [recording, setRecording] = useState(false),
    /** 清除绑定 */
    handleClear = (): void => {
      onChange("");
      setRecording(false);
    },
    /** 展示文案：录制中提示，否则显示当前绑定或录制入口文案 */
    resolveDisplayText = (active: boolean, current: string): string => {
      if (active) {
        return SETTINGS_HOTKEY_RECORDING_TEXT;
      }
      return current || SETTINGS_HOTKEY_RECORD_TEXT;
    };

  // #region 录制态捕获按键（取消/清除/录入三分支）
  useEffect(() => {
    if (!recording) {
      return noopCleanup;
    }
    const handleKeyDown = (event: KeyboardEvent): void => {
      // 阻止按键触发默认行为（如页面查找）
      event.preventDefault();
      const combo = comboFromKeyboardEvent(event);
      if (combo !== null) {
        onChange(combo);
        setRecording(false);
        return;
      }
      if (event.key === "Backspace" || event.key === "Delete") {
        onChange("");
      }
      // 其余按键（Escape 或非法键）一律结束录制
      setRecording(false);
    };
    window.addEventListener("keydown", handleKeyDown, true);
    return (): void => {
      window.removeEventListener("keydown", handleKeyDown, true);
    };
  }, [recording, onChange]);
  // #endregion

  // #region 渲染
  return (
    <div className={styles.recorderRow}>
      <span className={styles.recorderLabel}>{label}</span>
      <Button
        danger={recording}
        onClick={() => {
          setRecording(!recording);
        }}
        onContextMenu={() => {
          handleClear();
        }}
        size="small"
        title={SETTINGS_HOTKEY_CLEAR_TITLE}
      >
        {resolveDisplayText(recording, value)}
      </Button>
    </div>
  );
  // #endregion
};

// #endregion

export default HotkeyRecorder;
