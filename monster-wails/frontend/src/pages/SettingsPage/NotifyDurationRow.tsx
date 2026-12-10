import type { NotifyDurationRowProps } from "./type";
import {
  MAX_NOTIFY_DURATION_MS,
  MIN_NOTIFY_DURATION_MS,
  NOTIFY_DURATION_STEP_MS,
  SETTINGS_NOTIFY_DURATION_EXTRA,
  SETTINGS_NOTIFY_DURATION_UNIT,
} from "../../configs";
import { InputNumber, Typography } from "antd";
import React, { useEffect, useState } from "react";
import styles from "./index.module.less";

// #region 纯函数工具

/**
 * 校验并提交草稿时长：非法值回退当前值，合法且变更时触发保存
 * @param draft 输入框草稿值
 * @param current 当前已保存时长
 * @param onSave 保存回调
 * @returns 提交后的输入框值
 */
const
  commitDurationDraft = (
    draft: number | null,
    current: number,
    onSave: (durationMs: number) => void,
  ): number => {
    if (draft === null || draft < MIN_NOTIFY_DURATION_MS || draft > MAX_NOTIFY_DURATION_MS) {
      return current;
    }
    if (draft !== current) {
      onSave(draft);
    }
    return draft;
  },
  /**
   * 通知显示时长配置行：本地草稿编辑，失焦或回车时校验并保存
   * @param props 组件属性
   * @returns 通知时长配置行
   */
  NotifyDurationRow: React.FC<NotifyDurationRowProps> = (props) => {
  const
    { label, value, onSave } = props,
    /** 输入框草稿值（null 表示用户清空待重输） */
    [draft, setDraft] = useState<number | null>(value),
    /** 失焦 / 回车提交草稿 */
    handleCommit = (): void => {
      setDraft(commitDurationDraft(draft, value, onSave));
    };

  // 外部保存值更新时同步草稿
  useEffect(() => {
    setDraft(value);
  }, [value]);

  // #region 渲染
  return (
    <>
      <div className={styles.switchRow}>
        <span className={styles.recorderLabel}>{label}</span>
        <div className={styles.durationControl}>
          <InputNumber
            max={MAX_NOTIFY_DURATION_MS}
            min={MIN_NOTIFY_DURATION_MS}
            onBlur={handleCommit}
            onChange={setDraft}
            onPressEnter={handleCommit}
            precision={0}
            step={NOTIFY_DURATION_STEP_MS}
            value={draft ?? value}
          />
          <span className={styles.durationUnit}>{SETTINGS_NOTIFY_DURATION_UNIT}</span>
        </div>
      </div>
      <Typography.Text type="secondary">{SETTINGS_NOTIFY_DURATION_EXTRA}</Typography.Text>
    </>
  );
  // #endregion
};

// #endregion

export default NotifyDurationRow;
