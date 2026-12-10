import type { HotkeyRecorderProps } from "./type";
import {
  HOTKEY_MODIFIER_KEYS,
  SETTINGS_HOTKEY_CLEAR_TITLE,
  SETTINGS_HOTKEY_RECORDING_TEXT,
  SETTINGS_HOTKEY_RECORD_TEXT,
  ZERO,
} from "../../configs";
import { Button } from "antd";
import React, { useEffect, useState } from "react";
import { comboFromKeyboardEvent } from "../../utils/hotkeyFormat";
import styles from "./index.module.less";

// #region 纯函数工具

/** 录制按键动作回调集 */
interface RecorderKeyActions {
  /** 更新已按修饰键 */
  onModifiers: (modifiers: string[]) => void;
  /** 取消并结束录制 */
  onFinish: () => void;
  /** 清除绑定并结束录制 */
  onClear: () => void;
  /** 录入合法组合键并结束录制 */
  onCommit: (combo: string) => void;
}

const
  /** 修饰键字段与规范名映射表 */
  MODIFIER_FLAGS = [
    ["ctrlKey", "Ctrl"],
    ["altKey", "Alt"],
    ["shiftKey", "Shift"],
    ["metaKey", "Meta"],
  ] as const,
  /**
   * 提取当前按下的修饰键规范名列表
   * @param event 键盘事件
   * @returns 修饰键名称列表
   */
  collectModifiers = (event: KeyboardEvent): string[] =>
    MODIFIER_FLAGS.filter(([flag]) => event[flag]).map(([, name]) => name),
  /**
   * 计算录制中展示文案
   * @param modifiers 已按修饰键列表
   * @returns 录制提示或修饰键前缀
   */
  resolveRecordingText = (modifiers: string[]): string => {
    if (modifiers.length === ZERO) {
      return SETTINGS_HOTKEY_RECORDING_TEXT;
    }
    return `${modifiers.join("+")}…`;
  },
  /**
   * 计算按钮展示文案
   * @param active 是否录制中
   * @param current 当前绑定
   * @param modifiers 已按修饰键列表
   * @returns 按钮文案
   */
  resolveDisplayText = (active: boolean, current: string, modifiers: string[]): string => {
    if (active) {
      return resolveRecordingText(modifiers);
    }
    if (current === "") {
      return SETTINGS_HOTKEY_RECORD_TEXT;
    }
    return current;
  },
  /**
   * 处理特殊按键（长按重复忽略 / Escape 取消 / 退格清除）
   * @param event 键盘事件
   * @param actions 动作回调集
   * @returns 是否已消费该按键
   */
  handleSpecialKey = (event: KeyboardEvent, actions: RecorderKeyActions): boolean => {
    if (event.repeat) {
      return true;
    }
    if (event.key === "Escape") {
      actions.onFinish();
      return true;
    }
    if (event.key === "Backspace" || event.key === "Delete") {
      actions.onClear();
      return true;
    }
    return false;
  },
  /**
   * 分发录制态按键事件（修饰键保持 / Escape 取消 / 退格清除 / 合法组合录入）
   * @param event 键盘事件
   * @param actions 动作回调集
   */
  dispatchRecorderKey = (event: KeyboardEvent, actions: RecorderKeyActions): void => {
    event.preventDefault();
    if (handleSpecialKey(event, actions)) {
      return;
    }
    const combo = comboFromKeyboardEvent(event);
    if (combo !== null) {
      actions.onCommit(combo);
      return;
    }
    if (HOTKEY_MODIFIER_KEYS.has(event.key)) {
      actions.onModifiers(collectModifiers(event));
    }
  },
  /**
   * 快捷键录制器：点击进入录制态捕获下一次按键组合（修饰键按下时保持录制），Escape 取消，右键清除绑定
   * @param props 组件属性
   * @returns 录制器控件
   */
  HotkeyRecorder: React.FC<HotkeyRecorderProps> = (props) => {
    const
      /** 空清理函数：非录制状态无需监听按键 */
      noopCleanup = (): void => {
        // 非录制状态无需清理
      },
      { label, value, onChange } = props,
      /** 录制中状态 */
      [recording, setRecording] = useState(false),
      /** 录制中已按下的修饰键列表 */
      [pendingModifiers, setPendingModifiers] = useState<string[]>([]),
      /** 清除绑定 */
      handleClear = (): void => {
        onChange("");
        setRecording(false);
        setPendingModifiers([]);
      };

    // #region 录制态键盘监听
    useEffect(() => {
      if (!recording) {
        return noopCleanup;
      }
      const
        finishRecording = (): void => {
          setRecording(false);
          setPendingModifiers([]);
        },
        handleKeyDown = (event: KeyboardEvent): void => {
          dispatchRecorderKey(event, {
            onClear: () => {
              onChange("");
              finishRecording();
            },
            onCommit: (combo: string) => {
              onChange(combo);
              finishRecording();
            },
            onFinish: finishRecording,
            onModifiers: setPendingModifiers,
          });
        },
        handleKeyUp = (event: KeyboardEvent): void => {
          if (HOTKEY_MODIFIER_KEYS.has(event.key)) {
            setPendingModifiers(collectModifiers(event));
          }
        };
      window.addEventListener("keydown", handleKeyDown, true);
      window.addEventListener("keyup", handleKeyUp, true);
      return (): void => {
        window.removeEventListener("keydown", handleKeyDown, true);
        window.removeEventListener("keyup", handleKeyUp, true);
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
            setPendingModifiers([]);
            setRecording(!recording);
          }}
          onContextMenu={(event) => {
            event.preventDefault();
            handleClear();
          }}
          size="small"
          title={SETTINGS_HOTKEY_CLEAR_TITLE}
        >
          {resolveDisplayText(recording, value, pendingModifiers)}
        </Button>
      </div>
    );
    // #endregion
  };

// #endregion

export default HotkeyRecorder;
