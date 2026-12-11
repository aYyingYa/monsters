import type { CloseConfirmModalProps } from "./type";
import type { CloseAction } from "../../types/settings";
import {
  CLOSE_ACTION_OPTIONS,
  CLOSE_MODAL_CANCEL_TEXT,
  CLOSE_MODAL_CONFIRM_TEXT,
  CLOSE_MODAL_CONTENT,
  CLOSE_MODAL_REMEMBER_LABEL,
  CLOSE_MODAL_TITLE,
} from "../../configs";
import { Checkbox, Modal, Radio, Typography } from "antd";
import React, { useEffect, useState } from "react";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import {
  confirmQuit,
  getSettings,
  hideMainWindow,
} from "../../services/wailsBridge";

// #region 关闭行为确认弹窗

/**
 * 关闭行为确认弹窗：未记住选择时由 Go 关闭拦截事件触发，支持当次选择隐藏至托盘或直接退出
 * @param props 组件属性
 * @returns 关闭确认弹窗
 */
const CloseConfirmModal: React.FC<CloseConfirmModalProps> = (props) => {
  const
    { open, onCancel } = props,
    message = useSafeMessage(),
    /** 当次选择的关闭行为 */
    [action, setAction] = useState<CloseAction>("tray"),
    /** 是否记住本次选择 */
    [remember, setRemember] = useState(false),
    /** 确认执行中 */
    [submitting, setSubmitting] = useState(false),
    /** 关闭弹窗并重置「记住选择」勾选，确保下次打开默认不勾选 */
    handleClose = (): void => {
      setRemember(false);
      onCancel();
    },
    handleConfirm = async (): Promise<void> => {
      setSubmitting(true);
      try {
        if (action === "quit") {
          await confirmQuit(remember);
          return;
        }
        await hideMainWindow(remember);
        handleClose();
      } catch (error) {
        message.warning(toErrorMessage(error));
      } finally {
        setSubmitting(false);
      }
    };

  // 每次打开时异步读取设置中的默认关闭行为
  useEffect(() => {
    let cancelled = false;
    if (open) {
      getSettings()
        .then((settings) => {
          if (!cancelled) {
            setAction(settings.closeAction);
          }
        })
        .catch(() => {
          if (!cancelled) {
            setAction("tray");
          }
        });
    }
    return (): void => {
      cancelled = true;
    };
  }, [open]);

  return (
    <Modal
      cancelText={CLOSE_MODAL_CANCEL_TEXT}
      confirmLoading={submitting}
      okText={CLOSE_MODAL_CONFIRM_TEXT}
      onCancel={handleClose}
      onOk={() => {
        handleConfirm().catch((): void => {
          // 异常已在 handleConfirm 内提示
        });
      }}
      open={open}
      title={CLOSE_MODAL_TITLE}
    >
      <div className={styles.content}>
        <Typography.Text>{CLOSE_MODAL_CONTENT}</Typography.Text>
        <Radio.Group
          className={styles.actionOptions}
          onChange={(event) => {
            setAction(event.target.value as CloseAction);
          }}
          options={CLOSE_ACTION_OPTIONS}
          value={action}
        />
        <Checkbox
          checked={remember}
          className={styles.remember}
          onChange={(event) => {
            setRemember(event.target.checked);
          }}
        >
          {CLOSE_MODAL_REMEMBER_LABEL}
        </Checkbox>
      </div>
    </Modal>
  );
};

// #endregion

export default CloseConfirmModal;
