import { ReloadOutlined } from "@ant-design/icons";
import { Button, Form, Popconfirm, Tooltip } from "antd";
import React from "react";
import {
  NO_TIME_RECORD_CANCEL_TEXT,
  NO_TIME_RECORD_OK_TEXT,
  TIMER_LABEL,
  TIMER_RESET_CONFIRM_TITLE,
  TIMER_RESET_TOOLTIP,
  ZERO,
} from "../../configs";
import type { TimerMode } from "../../types/App";
import { formatElapsedTime } from "../../utils/calc";
import styles from "./index.module.less";

// #region 计时器显示组件

/**
 * 计时器显示组件属性
 */
interface TimerDisplayProps {
  /**
   * 已运行毫秒数
   */
  elapsedMs: number;
  /**
   * 当前计时模式
   */
  mode: TimerMode;
  /**
   * 重置计时器回调
   */
  onResetTimer: () => Promise<void>;
}

/**
 * 计时器显示（label 右侧提供重置图标按钮，带二次确认防误触）
 * @param props 组件属性
 * @returns 计时器显示控件
 */
const TimerDisplay: React.FC<TimerDisplayProps> = (props) => {
  const
    { elapsedMs, mode, onResetTimer } = props,
    resetDisabled = elapsedMs === ZERO && mode === "idle",
    labelNode = (
      <span className={styles.timerLabel}>
        <span>{TIMER_LABEL}</span>
        <Popconfirm
          cancelText={NO_TIME_RECORD_CANCEL_TEXT}
          okText={NO_TIME_RECORD_OK_TEXT}
          onConfirm={onResetTimer}
          title={TIMER_RESET_CONFIRM_TITLE}
        >
          <Tooltip title={TIMER_RESET_TOOLTIP}>
            <Button
              aria-label={TIMER_RESET_TOOLTIP}
              disabled={resetDisabled}
              icon={<ReloadOutlined />}
              size="small"
              type="text"
            />
          </Tooltip>
        </Popconfirm>
      </span>
    );

  return (
    <Form.Item label={labelNode}>
      <span className={styles.timerDisplay}>{formatElapsedTime(elapsedMs)}</span>
    </Form.Item>
  );
};

// #endregion

export default TimerDisplay;
