import type { TransferKind } from "../../configs";

/** 数据导入导出按钮组属性 */
export interface DataTransferButtonsProps {
  /** 数据域类型（锄地 / 呱唧地，决定导入导出的数据范围与文件校验规则） */
  kind: TransferKind;
}
