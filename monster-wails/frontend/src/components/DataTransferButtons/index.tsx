import type { ChudiTransferData, GuajidiTransferData } from "../../types/transfer";
import type { DataTransferButtonsProps } from "./type";
import {
  TRANSFER_CANCELED_MESSAGE,
  TRANSFER_EXPORT_BUTTON_TEXT,
  TRANSFER_EXPORT_FAILURE_MESSAGE,
  TRANSFER_IMPORT_BUTTON_TEXT,
  TRANSFER_IMPORT_CONFIRM_CANCEL_TEXT,
  TRANSFER_IMPORT_CONFIRM_CONTENT,
  TRANSFER_IMPORT_CONFIRM_OK_TEXT,
  TRANSFER_IMPORT_CONFIRM_TITLE,
  TRANSFER_IMPORT_FAILURE_MESSAGE,
  TRANSFER_KIND_CHUDI,
  TRANSFER_KIND_GUAJIDI,
  TRANSFER_KIND_LABELS,
  type TransferKind,
} from "../../configs";
import { Button, Modal, Space } from "antd";
import { DownloadOutlined, UploadOutlined } from "@ant-design/icons";
import React, { useState } from "react";
import useSafeMessage from "../../hooks/useSafeMessage";
import { toErrorMessage } from "../../utils/error";
import {
  applyChudiImport,
  applyGuajidiImport,
  exportChudiData,
  exportGuajidiData,
  previewChudiImport,
  previewGuajidiImport,
} from "../../services/wailsBridge";

// #region 类型定义与模块级 helper（模块级单链）

/** 待确认的导入数据（判别联合，按数据域收窄类型；解析与校验已在 Go 侧完成） */
type PendingImport =
  | { data: ChudiTransferData; kind: typeof TRANSFER_KIND_CHUDI; summary: string }
  | { data: GuajidiTransferData; kind: typeof TRANSFER_KIND_GUAJIDI; summary: string };

/**
 * 按数据域导出（Go 侧弹保存对话框并写盘）
 * @param kind 数据域类型
 * @returns 结果提示文案
 */
const exportByKind = (kind: TransferKind): Promise<string> => {
  if (kind === TRANSFER_KIND_CHUDI) {
    return exportChudiData();
  }
  return exportGuajidiData();
},
  /**
   * 按数据域预览导入（Go 侧弹打开对话框、读文件并解析校验）
   * @param kind 数据域类型
   * @returns 待确认导入数据；用户取消文件选择时返回 null
   */
  buildPendingImport = async (kind: TransferKind): Promise<PendingImport | null> => {
    if (kind === TRANSFER_KIND_CHUDI) {
      const preview = await previewChudiImport();
      if (preview.canceled) {
        return null;
      }
      return { data: preview.data, kind: TRANSFER_KIND_CHUDI, summary: preview.summary };
    }
    const preview = await previewGuajidiImport();
    if (preview.canceled) {
      return null;
    }
    return { data: preview.data, kind: TRANSFER_KIND_GUAJIDI, summary: preview.summary };
  },
  /**
   * 应用导入数据（全量覆盖，Go 侧写库）
   * @param pendingImport 待确认导入数据
   * @returns 结果提示文案
   */
  applyPendingImport = (pendingImport: PendingImport): Promise<string> => {
    if (pendingImport.kind === TRANSFER_KIND_CHUDI) {
      return applyChudiImport(pendingImport.data);
    }
    return applyGuajidiImport(pendingImport.data);
  },
  /**
   * 导入应用异常转用户可读的提示文案
   * @param error 捕获的异常
   * @returns 提示文案
   */
  resolveImportFailureMessage = (error: unknown): string => {
    if (error instanceof Error) {
      return toErrorMessage(error);
    }
    return TRANSFER_IMPORT_FAILURE_MESSAGE;
  },
  /**
   * 数据导入导出按钮组：导出走系统保存对话框；导入经 Go 侧解析校验 + 覆盖确认后应用并刷新页面
   * @param props 组件属性
   * @returns 导入导出按钮组
   */
  DataTransferButtons: React.FC<DataTransferButtonsProps> = (props) => {
    const
      { kind } = props,
      message = useSafeMessage(),
      /** 已通过解析、等待用户确认的导入数据 */
      [pendingImport, setPendingImport] = useState<PendingImport | null>(null),
      /** 导入应用进行中（确认按钮 loading，防止重复提交） */
      [importing, setImporting] = useState(false),
      /** 当前数据域中文标签 */
      kindLabel = TRANSFER_KIND_LABELS[kind],

      /** 导出：Go 侧弹保存对话框并写盘，结果文案 toast 展示 */
      handleExport = async (): Promise<void> => {
        try {
          const result = await exportByKind(kind);
          message.success(result);
        } catch {
          message.error(TRANSFER_EXPORT_FAILURE_MESSAGE);
        }
      },

      /** 导入：Go 侧弹打开对话框并解析校验，通过后进入确认弹窗 */
      handleImportPick = async (): Promise<void> => {
        try {
          const pending = await buildPendingImport(kind);
          if (pending === null) {
            message.info(TRANSFER_CANCELED_MESSAGE);
            return;
          }
          setPendingImport(pending);
        } catch (error) {
          message.warning(toErrorMessage(error));
        }
      },

      /** 确认导入：全量覆盖写入存储，成功后刷新页面加载新数据 */
      handleConfirmImport = async (): Promise<void> => {
        if (pendingImport === null) {
          return;
        }
        setImporting(true);
        try {
          const result = await applyPendingImport(pendingImport);
          message.success(result);
          window.location.reload();
        } catch (error) {
          setImporting(false);
          message.error(resolveImportFailureMessage(error));
        }
      },

      /** 取消导入：关闭弹窗并清空待导入数据 */
      handleCancelImport = (): void => {
        setPendingImport(null);
        setImporting(false);
      };

    // #region 渲染
    return (
      <>
        <Space>
          <Button
            icon={<UploadOutlined />}
            onClick={() => {
              handleImportPick().catch((): void => {
                // 预览异常已在 handleImportPick 内统一提示
              });
            }}
          >
            {TRANSFER_IMPORT_BUTTON_TEXT}
          </Button>
          <Button
            icon={<DownloadOutlined />}
            onClick={() => {
              handleExport().catch((): void => {
                // 导出异常已在 handleExport 内统一提示
              });
            }}
          >
            {TRANSFER_EXPORT_BUTTON_TEXT}
          </Button>
        </Space>
        <Modal
          cancelText={TRANSFER_IMPORT_CONFIRM_CANCEL_TEXT}
          okButtonProps={{ danger: true, loading: importing }}
          okText={TRANSFER_IMPORT_CONFIRM_OK_TEXT}
          onCancel={handleCancelImport}
          onOk={() => {
            handleConfirmImport().catch((): void => {
              // 应用异常已在 handleConfirmImport 内统一提示
            });
          }}
          open={pendingImport !== null}
          title={TRANSFER_IMPORT_CONFIRM_TITLE}
        >
          <p>
            将导入{kindLabel}数据：{pendingImport?.summary ?? ""}
          </p>
          <p>{TRANSFER_IMPORT_CONFIRM_CONTENT}</p>
        </Modal>
      </>
    );
    // #endregion
  };

// #endregion

export default DataTransferButtons;
