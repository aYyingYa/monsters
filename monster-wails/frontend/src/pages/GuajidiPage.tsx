import type { AccountFormValues, AccountRecord, AccountView } from "../types/App";
import {
  DELETE_SUCCESS_MESSAGE,
  EDIT_SUCCESS_MESSAGE,
  GUAJIDI_ADD_BUTTON_TEXT,
  GUAJIDI_ADD_SUCCESS_MESSAGE,
  GUAJIDI_EMPTY_DESCRIPTION,
  GUAJIDI_PAGE_TITLE,
  TRANSFER_KIND_GUAJIDI,
  ZERO,
} from "../configs";
import { Button, Empty, Space, Spin, Typography } from "antd";
import AccountCard from "../components/AccountCard";
import AccountEditModal from "../components/AccountEditModal";
import DataTransferButtons from "../components/DataTransferButtons";
import { PlusOutlined } from "@ant-design/icons";
import React, { useState } from "react";
import useAccountStorage from "../hooks/useAccountStorage";
import styles from "./GuajidiPage.module.less";
import useSafeMessage from "../hooks/useSafeMessage";
import { toErrorMessage } from "../utils/error";

// #region 呱唧地页面组件
/**
 * 呱唧地页面（账号卡片增删改查，校验与持久化在 Go 侧）
 * @returns 呱唧地页面组件
 */
const GuajidiPage: React.FC = () => {
  // #region 状态与数据处理
  const
    message = useSafeMessage(),
    { accounts, addAccount, loading, removeAccount, updateAccount } = useAccountStorage(),
    [modalOpen, setModalOpen] = useState(false),
    [editingAccount, setEditingAccount] = useState<AccountRecord | null>(null),
    /** 打开新增弹窗 */
    handleOpenAdd = (): void => {
      setEditingAccount(null);
      setModalOpen(true);
    },
    /** 打开编辑弹窗 */
    handleOpenEdit = (account: AccountRecord): void => {
      setEditingAccount(account);
      setModalOpen(true);
    },
    /** 关闭弹窗 */
    handleCloseModal = (): void => {
      setModalOpen(false);
      setEditingAccount(null);
    },
    /** 提交表单（新增或更新），Go 侧校验失败时展示错误 */
    handleSubmit = async (values: AccountFormValues): Promise<void> => {
      try {
        if (editingAccount) {
          await updateAccount(editingAccount.id, values);
          message.success(EDIT_SUCCESS_MESSAGE);
        } else {
          await addAccount(values);
          message.success(GUAJIDI_ADD_SUCCESS_MESSAGE);
        }
        handleCloseModal();
      } catch (error) {
        message.warning(toErrorMessage(error));
      }
    },
    /** 删除账号 */
    handleDelete = async (id: string): Promise<void> => {
      try {
        await removeAccount(id);
        message.success(DELETE_SUCCESS_MESSAGE);
      } catch (error) {
        message.error(toErrorMessage(error));
      }
    },
    /** 渲染内容区（加载中 / 空列表 / 卡片网格） */
    renderContent = (): React.ReactNode => {
      if (loading) {
        return (
          <div className={styles.loadingWrap}>
            <Spin />
          </div>
        );
      }
      if (accounts.length === ZERO) {
        return <Empty description={GUAJIDI_EMPTY_DESCRIPTION} />;
      }
      return (
        <div className={styles.cardGrid}>
          {accounts.map((view: AccountView) => (
            <AccountCard
              key={view.record.id}
              onDelete={() => {
                handleDelete(view.record.id).catch((): void => {
                  // 删除失败时保持现状，由用户重试
                });
              }}
              onEdit={handleOpenEdit}
              view={view}
            />
          ))}
        </div>
      );
    };
  // #endregion

  // #region 渲染
  return (
    <div className={styles.guajidi}>
      <div className={styles.header}>
        <Typography.Title
          className={styles.title}
          level={3}
        >
          {GUAJIDI_PAGE_TITLE}
        </Typography.Title>
        <Space>
          <DataTransferButtons kind={TRANSFER_KIND_GUAJIDI} />
          <Button
            icon={<PlusOutlined />}
            onClick={handleOpenAdd}
            type="primary"
          >
            {GUAJIDI_ADD_BUTTON_TEXT}
          </Button>
        </Space>
      </div>
      {renderContent()}
      <AccountEditModal
        initialValues={editingAccount}
        onCancel={handleCloseModal}
        onOk={handleSubmit}
        open={modalOpen}
      />
    </div>
  );
  // #endregion
};
// #endregion

export default GuajidiPage;
