import type { ChudiTransferData, GuajidiTransferData, TransferBundle } from "./types";
import type { Monster } from "../../types/App";
import createLocalForageAccountService from "../localForageAccountService";
import createLocalForageMonsterService from "../localForageMonsterService";
import { loadFormDefaults, loadNameMonsterMap } from "../monsterHistoryService";
import {
  TRANSFER_APP_NAME,
  TRANSFER_FORMAT_VERSION,
  TRANSFER_KIND_CHUDI,
  TRANSFER_KIND_GUAJIDI,
} from "../../configs";

// #region 导出数据构建（模块级单链）

const
  /**
   * 构建锄地导出信封（读取全部日期记录与历史状态）
   * @returns 锄地导出信封
   */
  buildChudiBundle = async (): Promise<TransferBundle<ChudiTransferData>> => {
    const
      monsterService = createLocalForageMonsterService(),
      dates = await monsterService.listDates(),
      files: Record<string, Monster[]> = {},
      nameMonsterMap = await loadNameMonsterMap();
    await Promise.all(
      dates.map(async (date): Promise<void> => {
        files[date] = await monsterService.loadByDate(date);
      })
    );
    return {
      app: TRANSFER_APP_NAME,
      data: {
        dates,
        files,
        history: {
          formDefaults: await loadFormDefaults(),
          nameMonsterMap,
          nameOrder: Object.keys(nameMonsterMap),
        },
      },
      exportedAt: Date.now(),
      kind: TRANSFER_KIND_CHUDI,
      version: TRANSFER_FORMAT_VERSION,
    };
  },
  /**
   * 构建呱唧地导出信封（读取全部账号记录）
   * @returns 呱唧地导出信封
   */
  buildGuajidiBundle = async (): Promise<TransferBundle<GuajidiTransferData>> => {
    const accountService = createLocalForageAccountService();
    return {
      app: TRANSFER_APP_NAME,
      data: { accounts: await accountService.listAccounts() },
      exportedAt: Date.now(),
      kind: TRANSFER_KIND_GUAJIDI,
      version: TRANSFER_FORMAT_VERSION,
    };
  };

// #endregion

export { buildChudiBundle, buildGuajidiBundle };
