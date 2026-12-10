import type { ChudiTransferData, GuajidiTransferData, TransferBundle } from "./types";
import type { Monster } from "../../types/App";
import {
  JSON_INDENT_WIDTH,
} from "./guards";
import {
  TRANSFER_FILE_EXTENSION,
  TRANSFER_FILE_TIMESTAMP_FORMAT,
  TRANSFER_KIND_LABELS,
  type TransferKind,
  ZERO,
} from "../../configs";
import dayjs from "dayjs";

// #region 文件名、下载与描述文案（模块级单链）

const
  /**
   * 生成导出文件名（如 monster-锄地-20261210-153045.json）
   * @param kind 数据域类型
   * @param exportedAt 导出时间戳（Unix 毫秒）
   * @returns 导出文件名
   */
  buildTransferFileName = (kind: TransferKind, exportedAt: number): string =>
    `monster-${TRANSFER_KIND_LABELS[kind]}-${dayjs(exportedAt).format(TRANSFER_FILE_TIMESTAMP_FORMAT)}${TRANSFER_FILE_EXTENSION}`,
  /**
   * 触发浏览器下载导出文件
   * @param bundle 导出信封
   * @param kind 数据域类型
   */
  downloadTransferBundle = (
    bundle: TransferBundle<ChudiTransferData | GuajidiTransferData>,
    kind: TransferKind
  ): void => {
    const
      blob = new Blob([JSON.stringify(bundle, null, JSON_INDENT_WIDTH)], { type: "application/json" }),
      downloadUrl = URL.createObjectURL(blob),
      anchor = document.createElement("a");
    anchor.href = downloadUrl;
    anchor.download = buildTransferFileName(kind, bundle.exportedAt);
    anchor.click();
    URL.revokeObjectURL(downloadUrl);
  },
  /**
   * 生成锄地导入确认弹窗的数据概况
   * @param data 锄地数据体
   * @returns 数据概况文案
   */
  describeChudiData = (data: ChudiTransferData): string => {
    const totalMonsters = Object.values(data.files).reduce(
      (sum: number, monsters: Monster[]) => sum + monsters.length,
      ZERO
    );
    return `共 ${data.dates.length} 个日期文件、${totalMonsters} 条怪物记录、${data.history.nameOrder.length} 条名称历史`;
  },
  /**
   * 生成呱唧地导入确认弹窗的数据概况
   * @param data 呱唧地数据体
   * @returns 数据概况文案
   */
  describeGuajidiData = (data: GuajidiTransferData): string => `共 ${data.accounts.length} 个账号`;

// #endregion

export { buildTransferFileName, describeChudiData, describeGuajidiData, downloadTransferBundle };
