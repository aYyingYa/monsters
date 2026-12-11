import {
  MANUAL_UPDATE_CHECK_EVENT,
  UPDATE_DOWNLOADING_TEXT,
  UPDATE_EMPTY_NOTES_TEXT,
  UPDATE_IGNORE_SUCCESS_MESSAGE,
  UPDATE_IGNORE_TEXT,
  UPDATE_LATER_TEXT,
  UPDATE_MODAL_TITLE_PREFIX,
  UPDATE_NOW_TEXT,
  UPDATE_OPEN_DOWNLOAD_PAGE_TEXT,
  UPDATE_PROGRESS_HINT,
  UPDATE_PUBLISHED_PREFIX,
} from "../../configs";
import { Alert, Button, Modal, Progress, Space, Typography } from "antd";
import React, { useCallback, useEffect, useState } from "react";
import type { UpdateInfo } from "../../types/App";
import MarkdownNotes from "../MarkdownNotes";
import {
  downloadAndApplyUpdate,
  ignoreUpdateVersion,
  onUpdateAvailable,
  onUpdateProgress,
  openExternalURL,
} from "../../services/wailsBridge";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";

// #region 纯函数工具与全局更新提示弹窗

const
  /** 初始下载进度 */
  INITIAL_PROGRESS = 0,
  /**
   * 计算主按钮文案
   * @param info 更新信息
   * @param submitting 是否正在下载替换
   * @returns 按钮文案
   */
  resolvePrimaryText = (info: UpdateInfo, submitting: boolean): string => {
    if (!info.canAutoApply) {
      return UPDATE_OPEN_DOWNLOAD_PAGE_TEXT;
    }
    if (submitting) {
      return UPDATE_DOWNLOADING_TEXT;
    }
    return UPDATE_NOW_TEXT;
  },
  /**
   * 截取发布日期（YYYY-MM-DD）
   * @param raw ISO 时间字符串
   * @returns 日期文本
   */
  formatPublishedDate = (raw: string): string => raw.split("T")[INITIAL_PROGRESS]?.split(" ")[INITIAL_PROGRESS] ?? raw,
  /**
   * 执行自动下载替换并统一捕获异常
   * @param onError 失败回调
   */
  requestAutoUpdate = async (onError: (message: string) => void): Promise<void> => {
    try {
      await downloadAndApplyUpdate();
    } catch (error) {
      onError(toErrorMessage(error));
    }
  },
  /**
   * 全局更新提示弹窗：接收启动自动检查与设置页手动检查事件，展示更新日志、下载进度并触发替换重启
   * @returns 更新弹窗
   */
  UpdateModal: React.FC = () => {
    const
      message = useSafeMessage(),
      [info, setInfo] = useState<UpdateInfo | null>(null),
      [progress, setProgress] = useState<number | null>(null),
      [submitting, setSubmitting] = useState(false),
      [errorText, setErrorText] = useState(""),
      publishedDate = formatPublishedDate(info?.publishedAt ?? ""),
      openWithInfo = useCallback((next: UpdateInfo): void => {
        setProgress(null);
        setErrorText("");
        setSubmitting(false);
        setInfo(next);
      }, []),
      handleClose = (): void => {
        if (!submitting) {
          setInfo(null);
        }
      },
      handleIgnore = async (): Promise<void> => {
        if (info === null) {
          return;
        }
        try {
          await ignoreUpdateVersion(info.latestVersion);
          setInfo(null);
          message.success(UPDATE_IGNORE_SUCCESS_MESSAGE);
        } catch (error) {
          message.warning(toErrorMessage(error));
        }
      },
      handleUpdate = async (): Promise<void> => {
        if (info === null) {
          return;
        }
        if (!info.canAutoApply) {
          openExternalURL(info.releasePageUrl);
          setInfo(null);
          return;
        }
        setSubmitting(true);
        setErrorText("");
        await requestAutoUpdate((errorMessage) => {
          setErrorText(errorMessage);
          setSubmitting(false);
        });
      };

    // 订阅启动自动检查事件与设置页手动检查事件
    useEffect(() => {
      const
        offAvailable = onUpdateAvailable(openWithInfo),
        handleManual = (event: Event): void => {
          const { detail } = event as CustomEvent<UpdateInfo>;
          if (detail?.hasUpdate) {
            openWithInfo(detail);
          }
        };
      window.addEventListener(MANUAL_UPDATE_CHECK_EVENT, handleManual);
      return (): void => {
        offAvailable();
        window.removeEventListener(MANUAL_UPDATE_CHECK_EVENT, handleManual);
      };
    }, [openWithInfo]);

    // 弹窗打开期间订阅下载进度
    useEffect(() => {
      if (info === null) {
        return (): void => {
          // 弹窗未打开时无需订阅进度
        };
      }
      return onUpdateProgress(setProgress);
    }, [info]);

    if (info === null) {
      return null;
    }
    return (
      <Modal
        closable={!submitting}
        footer={
          <Space>
            <Button
              disabled={submitting}
              onClick={() => {
                handleIgnore().catch((): void => {
                  // 异常已在 handleIgnore 内提示
                });
              }}
            >
              {UPDATE_IGNORE_TEXT}
            </Button>
            <Button disabled={submitting} onClick={handleClose}>
              {UPDATE_LATER_TEXT}
            </Button>
            <Button
              loading={submitting}
              onClick={() => {
                handleUpdate().catch((): void => {
                  // 异常已在 requestAutoUpdate 内展示
                });
              }}
              type="primary"
            >
              {resolvePrimaryText(info, submitting)}
            </Button>
          </Space>
        }
        mask={{ closable: false }}
        onCancel={handleClose}
        open
        title={`${UPDATE_MODAL_TITLE_PREFIX} ${info.latestVersion}`}
      >
        <Typography.Paragraph className={styles.versionLine}>
          当前版本：v{info.currentVersion} → 最新版本：{info.latestVersion}
          {publishedDate && `（${UPDATE_PUBLISHED_PREFIX}${publishedDate}）`}
        </Typography.Paragraph>
        <div className={styles.notes}>
          <MarkdownNotes content={info.releaseNotes} emptyText={UPDATE_EMPTY_NOTES_TEXT} />
        </div>
        {submitting && (
          <div className={styles.progressWrap}>
            <Progress percent={progress ?? INITIAL_PROGRESS} size="small" status="active" />
            <Typography.Text type="secondary">{UPDATE_PROGRESS_HINT}</Typography.Text>
          </div>
        )}
        {errorText && (
          <Alert
            className={styles.errorText}
            description="可点击「前往下载」手动下载更新包。"
            message={errorText}
            showIcon
            type="error"
          />
        )}
      </Modal>
    );
  };

export default UpdateModal;
// #endregion
