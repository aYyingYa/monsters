import type { AccountCardProps } from "./type";
import { CopyOutlined } from "@ant-design/icons";
import {
  ACCOUNT_CARD_ACCOUNT_TOOLTIP,
  ACCOUNT_CARD_COPY_ACCOUNT_FAILURE_MESSAGE,
  ACCOUNT_CARD_COPY_ACCOUNT_SUCCESS_MESSAGE,
  ACCOUNT_CARD_COPY_BUTTON_TOOLTIP,
  ACCOUNT_CARD_COPY_CREDENTIAL_FAILURE_MESSAGE,
  ACCOUNT_CARD_COPY_CREDENTIAL_SUCCESS_MESSAGE,
  ACCOUNT_CARD_COPY_UID_FAILURE_MESSAGE,
  ACCOUNT_CARD_COPY_UID_SUCCESS_MESSAGE,
  ACCOUNT_CARD_UID_TOOLTIP,
  ZERO,
} from "../../configs";
import { Button, Card, Tooltip, Typography } from "antd";
import ContextMenu from "../ContextMenu";
import React, { useState } from "react";
import { copyText } from "../../services/wailsBridge";
import styles from "./index.module.less";
import useSafeMessage from "../../hooks/useSafeMessage";

// #region 类型定义
/**
 * 右键菜单定位状态
 */
interface MenuState {
  /**
   * 菜单横坐标（像素）
   */
  clientX: number;
  /**
   * 菜单纵坐标（像素）
   */
  clientY: number;
}
// #endregion

// #region 账号卡片组件
/**
 * 呱唧地账号卡片（右键唤出编辑/删除菜单；脱敏与高亮已在 Go 侧算好）
 * @param props 组件属性
 * @returns 账号卡片控件
 */
const AccountCard: React.FC<AccountCardProps> = (props) => {
  const
    { view, onDelete, onEdit } = props,
    { record } = view,
    message = useSafeMessage(),
    [menuState, setMenuState] = useState<MenuState | null>(null),
    /**
     * 复制文本并提示结果
     * @param text 待复制文本
     * @param successMessage 成功提示
     * @param failureMessage 失败提示
     */
    copyWithFeedback = async (text: string, successMessage: string, failureMessage: string): Promise<void> => {
      const isCopied = await copyText(text).catch(() => false);
      if (isCopied) {
        message.success(successMessage);
      } else {
        message.error(failureMessage);
      }
    },
    /** 点击uid：仅复制uid */
    handleCopyUid = async (): Promise<void> => {
      await copyWithFeedback(record.uid, ACCOUNT_CARD_COPY_UID_SUCCESS_MESSAGE, ACCOUNT_CARD_COPY_UID_FAILURE_MESSAGE);
    },
    /** 点击复制按钮：复制uid + 账号名 */
    handleCopyAccount = async (): Promise<void> => {
      await copyWithFeedback(
        `${record.uid} ${record.accountName}`,
        ACCOUNT_CARD_COPY_ACCOUNT_SUCCESS_MESSAGE,
        ACCOUNT_CARD_COPY_ACCOUNT_FAILURE_MESSAGE
      );
    },
    /** 点击脱敏账号：复制账号 + 密码 */
    handleCopyCredential = async (): Promise<void> => {
      await copyWithFeedback(
        `${record.account} ${record.password}`,
        ACCOUNT_CARD_COPY_CREDENTIAL_SUCCESS_MESSAGE,
        ACCOUNT_CARD_COPY_CREDENTIAL_FAILURE_MESSAGE
      );
    },
    /** 卡片右键：唤出编辑/删除菜单 */
    handleContextMenu = (event: React.MouseEvent): void => {
      event.preventDefault();
      setMenuState({ clientX: event.clientX, clientY: event.clientY });
    },
    /** 关闭右键菜单 */
    closeMenu = (): void => {
      setMenuState(null);
    },
    /** 菜单编辑：打开编辑弹窗 */
    handleMenuEdit = (): void => {
      onEdit(record);
      closeMenu();
    },
    /** 菜单删除确认 */
    handleMenuDelete = (): void => {
      onDelete();
      closeMenu();
    };

  // #region 渲染
  let infoExtraNode: React.ReactNode = null;
  if (record.extraInfo?.trim()) {
    /** 额外信息内容：命中高亮规则时叠加马克笔底色（Go 侧判定） */
    let extraContent: React.ReactNode = record.extraInfo;
    if (view.extraHighlighted) {
      extraContent = <span className={styles.extraHighlight}>{record.extraInfo}</span>;
    }
    infoExtraNode = (
      <div className={styles.infoExtra}>
        <Typography.Paragraph
          className={styles.extraText}
          ellipsis={{ rows: 2, tooltip: record.extraInfo }}
        >
          {extraContent}
        </Typography.Paragraph>
      </div>
    );
  }
  return (
    <div onContextMenu={handleContextMenu}>
      <Card
        className={styles.accountCard}
        size="small"
      >
        <div className={styles.uidRow}>
          <Tooltip title={ACCOUNT_CARD_UID_TOOLTIP}>
            <Typography.Text
              className={styles.uidText}
              onClick={handleCopyUid}
            >
              {record.uid}
            </Typography.Text>
          </Tooltip>
          <Tooltip title={ACCOUNT_CARD_COPY_BUTTON_TOOLTIP}>
            <Button
              aria-label={ACCOUNT_CARD_COPY_BUTTON_TOOLTIP}
              icon={<CopyOutlined />}
              onClick={handleCopyAccount}
              shape="circle"
              size="small"
              type="text"
            />
          </Tooltip>
        </div>
        <div className={styles.infoGrid}>
          <div className={styles.infoMain}>
            <div className={styles.fieldRow}>
              <span className={styles.fieldLabel}>账号名</span>
              <span className={styles.fieldValue}>{record.accountName}</span>
            </div>
            <div className={styles.fieldRow}>
              <span className={styles.fieldLabel}>账号</span>
              <Tooltip title={ACCOUNT_CARD_ACCOUNT_TOOLTIP}>
                <Typography.Text
                  className={styles.accountText}
                  onClick={handleCopyCredential}
                >
                  {view.maskedAccount}
                </Typography.Text>
              </Tooltip>
            </div>
          </div>
          {infoExtraNode}
        </div>
      </Card>
      <ContextMenu
        left={menuState?.clientX ?? ZERO}
        onClose={closeMenu}
        onDelete={handleMenuDelete}
        onEdit={handleMenuEdit}
        open={menuState !== null}
        top={menuState?.clientY ?? ZERO}
      />
    </div>
  );
  // #endregion
};
// #endregion

export default AccountCard;
