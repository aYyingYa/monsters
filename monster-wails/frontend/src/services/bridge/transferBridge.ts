import type { ChudiImportPreview, ChudiTransferData, GuajidiImportPreview, GuajidiTransferData } from "../../types/transfer";
import { getBindings } from "./bindings";

// #region 数据导入导出桥接

/**
 * 导出锄地数据（Go 侧弹保存对话框并写盘）
 * @returns 结果提示文案（导出成功 / 已取消）
 */
export const exportChudiData = (): Promise<string> => getBindings().ExportChudiData(),
  /**
   * 打开文件对话框并解析校验锄地导入文件
   * @returns 导入预览（含数据与概况）
   */
  previewChudiImport = (): Promise<ChudiImportPreview> => getBindings().PreviewChudiImport(),
  /**
   * 应用锄地导入数据（全量覆盖）
   * @param data 预览接口返回的数据
   * @returns 结果提示文案
   */
  applyChudiImport = (data: ChudiTransferData): Promise<string> =>
    getBindings().ApplyChudiImport(data),
  /**
   * 导出呱唧地数据（Go 侧弹保存对话框并写盘）
   * @returns 结果提示文案（导出成功 / 已取消）
   */
  exportGuajidiData = (): Promise<string> => getBindings().ExportGuajidiData(),
  /**
   * 打开文件对话框并解析校验呱唧地导入文件
   * @returns 导入预览（含数据与概况）
   */
  previewGuajidiImport = (): Promise<GuajidiImportPreview> => getBindings().PreviewGuajidiImport(),
  /**
   * 应用呱唧地导入数据（全量覆盖）
   * @param data 预览接口返回的数据
   * @returns 结果提示文案
   */
  applyGuajidiImport = (data: GuajidiTransferData): Promise<string> =>
    getBindings().ApplyGuajidiImport(data);

// #endregion
