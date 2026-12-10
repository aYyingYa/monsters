import type { ChudiTransferData, GuajidiTransferData, TransferBundle } from "../../services/transfer/types";
import type { DataTransferButtonsProps } from "./type";
import {
  TRANSFER_EXPORT_BUTTON_TEXT,
  TRANSFER_EXPORT_FAILURE_MESSAGE,
  TRANSFER_EXPORT_SUCCESS_MESSAGE,
  TRANSFER_IMPORT_ACCEPT,
  TRANSFER_IMPORT_BUTTON_TEXT,
  TRANSFER_IMPORT_CONFIRM_CANCEL_TEXT,
  TRANSFER_IMPORT_CONFIRM_CONTENT,
  TRANSFER_IMPORT_CONFIRM_OK_TEXT,
  TRANSFER_IMPORT_CONFIRM_TITLE,
  TRANSFER_IMPORT_FAILURE_MESSAGE,
  TRANSFER_KIND_CHUDI,
  TRANSFER_KIND_GUAJIDI,
  TRANSFER_KIND_LABELS,
} from "../../configs";
import { Button, Modal, Space } from "antd";
import { DownloadOutlined, UploadOutlined } from "@ant-design/icons";
import React, { type ChangeEvent, useRef, useState } from "react";
import useSafeMessage from "../../hooks/useSafeMessage";
import { applyChudiData, applyGuajidiData } from "../../services/transfer/apply";
import { buildChudiBundle, buildGuajidiBundle } from "../../services/transfer/build";
import { describeChudiData, describeGuajidiData, downloadTransferBundle } from "../../services/transfer/file";
import { parseChudiTransferText } from "../../services/transfer/parseChudi";
import { parseGuajidiTransferText } from "../../services/transfer/parseGuajidi";

// #region 类型定义与模块级 helper（模块级单链）

/** 待确认的导入数据（判别联合，按数据域收窄类型） */
type PendingImport =
  | { data: ChudiTransferData; kind: typeof TRANSFER_KIND_CHUDI }
  | { data: GuajidiTransferData; kind: typeof TRANSFER_KIND_GUAJIDI };

/** 文件列表首个文件的下标 */
const INDEX_FIRST = 0,
  /**
   * 生成待确认导入的数据概况文案
   * @param pendingImport 待确认导入数据
   * @returns 数据概况文案
   */
  describePendingImport = (pendingImport: PendingImport): string => {
    if (pendingImport.kind === TRANSFER_KIND_CHUDI) {
      return describeChudiData(pendingImport.data);
    }
    return describeGuajidiData(pendingImport.data);
  },
  /**
   * 解析文件文本并组装待确认导入数据
   * @param text 文件文本内容
   * @param kind 数据域类型
   * @returns 待确认导入数据
   */
  buildPendingImport = (text: string, kind: DataTransferButtonsProps["kind"]): PendingImport => {
    if (kind === TRANSFER_KIND_CHUDI) {
      return { data: parseChudiTransferText(text), kind: TRANSFER_KIND_CHUDI };
    }
    return { data: parseGuajidiTransferText(text), kind: TRANSFER_KIND_GUAJIDI };
  },
  /**
   * 应用导入数据（全量覆盖写入存储）
   * @param pendingImport 待确认导入数据
   */
  applyPendingImport = async (pendingImport: PendingImport): Promise<void> => {
    if (pendingImport.kind === TRANSFER_KIND_CHUDI) {
      await applyChudiData(pendingImport.data);
      return;
    }
    await applyGuajidiData(pendingImport.data);
  },
  /**
   * 按数据域构建导出信封
   * @param kind 数据域类型
   * @returns 导出信封
   */
  buildBundleByKind = (
    kind: DataTransferButtonsProps["kind"]
  ): Promise<TransferBundle<ChudiTransferData | GuajidiTransferData>> => {
    if (kind === TRANSFER_KIND_CHUDI) {
      return buildChudiBundle();
    }
    return buildGuajidiBundle();
  },
  /**
   * 解析异常转用户可读的提示文案
   * @param error 捕获的异常
   * @returns 提示文案
   */
  resolveImportErrorMessage = (error: unknown): string => {
    if (error instanceof Error) {
      return error.message;
    }
    return TRANSFER_IMPORT_FAILURE_MESSAGE;
  },
  /**
   * 数据导入导出按钮组：导出触发浏览器下载，导入经解析校验 + 覆盖确认后应用并刷新页面
   * @param props 组件属性
   * @returns 导入导出按钮组
   */
  DataTransferButtons: React.FC<DataTransferButtonsProps> = (props) => {
    const
      { kind } = props,
      message = useSafeMessage(),
      /** 隐藏的文件选择输入框引用 */
      fileInputRef = useRef<HTMLInputElement>(null),
      /** 已通过解析、等待用户确认的导入数据 */
      [pendingImport, setPendingImport] = useState<PendingImport | null>(null),
      /** 导入应用进行中（确认按钮 loading，防止重复提交） */
      [importing, setImporting] = useState(false),
      /** 当前数据域中文标签 */
      kindLabel = TRANSFER_KIND_LABELS[kind],

      /** 导出：构建信封并触发浏览器下载 */
      handleExport = async (): Promise<void> => {
        try {
          const bundle = await buildBundleByKind(kind);
          downloadTransferBundle(bundle, kind);
          message.success(TRANSFER_EXPORT_SUCCESS_MESSAGE);
        } catch {
          message.error(TRANSFER_EXPORT_FAILURE_MESSAGE);
        }
      },

      /** 打开文件选择框 */
      handlePickFile = (): void => {
        fileInputRef.current?.click();
      },

      /** 读取选中文件并解析校验，通过后进入确认弹窗 */
      handleFileChange = async (event: ChangeEvent<HTMLInputElement>): Promise<void> => {
        const file = event.target.files?.[INDEX_FIRST];
        // 清空选择值，允许再次选择同一文件
        event.target.value = "";
        if (!file) {
          return;
        }
        try {
          const
            text = await file.text(),
            pending = buildPendingImport(text, kind);
          setPendingImport(pending);
        } catch (error) {
          message.error(resolveImportErrorMessage(error));
        }
      },

      /** 确认导入：全量覆盖写入存储，成功后刷新页面加载新数据 */
      handleConfirmImport = async (): Promise<void> => {
        if (pendingImport === null) {
          return;
        }
        setImporting(true);
        try {
          await applyPendingImport(pendingImport);
          window.location.reload();
        } catch {
          setImporting(false);
          message.error(TRANSFER_IMPORT_FAILURE_MESSAGE);
        }
      },

      /** 取消导入：关闭弹窗并清空待导入数据 */
      handleCancelImport = (): void => {
        setPendingImport(null);
        setImporting(false);
      };

    let pendingDescriptionText = "";
    if (pendingImport !== null) {
      pendingDescriptionText = describePendingImport(pendingImport);
    }

    // #region 渲染
    return (
      <>
        <Space>
          <Button
            icon={<UploadOutlined />}
            onClick={() => {
              handlePickFile();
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
        <input
          accept={TRANSFER_IMPORT_ACCEPT}
          hidden
          onChange={(event) => {
            handleFileChange(event).catch((): void => {
              // 解析异常已在 handleFileChange 内统一提示
            });
          }}
          ref={fileInputRef}
          type="file"
        />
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
            将导入{kindLabel}数据：{pendingDescriptionText}
          </p>
          <p>{TRANSFER_IMPORT_CONFIRM_CONTENT}</p>
        </Modal>
      </>
    );
    // #endregion
  };

// #endregion

export default DataTransferButtons;
