import type { ChudiTransferData, GuajidiTransferData, TransferHistory } from "./types";
import type { AccountRecord } from "../../types/App";
import type { MonsterStorageService } from "../storageService";
import createLocalForageAccountService from "../localForageAccountService";
import createLocalForageMonsterService from "../localForageMonsterService";
import { type NameMonsterMap, saveFormDefaults, saveNameMonsterMap } from "../monsterHistoryService";
import { ZERO } from "../../configs";

// #region 导入数据应用（全量覆盖，模块级单链）

const
  /**
   * 清空全部既有日期文件
   * @param service 怪物存储服务
   * @param existingDates 既有日期索引
   */
  clearAllDates = async (service: MonsterStorageService, existingDates: string[]): Promise<void> => {
    await Promise.all(
      existingDates.map(async (date): Promise<void> => {
        await service.deleteByDate(date);
      })
    );
  },
  /**
   * 按导入内容逐日期写入记录（空记录仅登记索引）。
   * 以 Promise 链串行执行，避免 localForage 索引读-改-写并发竞态
   * @param service 怪物存储服务
   * @param data 锄地数据体
   */
  writeAllDates = async (service: MonsterStorageService, data: ChudiTransferData): Promise<void> => {
    const writeChain = data.dates.reduce(
      (chain: Promise<void>, date: string) =>
        chain.then(async (): Promise<void> => {
          const monsters = data.files[date] ?? [];
          if (monsters.length > ZERO) {
            await service.saveByDate(date, monsters);
            return;
          }
          await service.ensureDate(date);
        }),
      Promise.resolve()
    );
    await writeChain;
  },
  /**
   * 按 nameOrder 键序重建名称映射（对象键序即最近使用顺序），遗漏键补到末尾
   * @param history 导入的历史结构
   * @returns 重建后的名称映射
   */
  rebuildNameMonsterMap = (history: TransferHistory): NameMonsterMap => {
    const nameMonsterMap: NameMonsterMap = {};
    for (const name of history.nameOrder) {
      const record = history.nameMonsterMap[name];
      if (record) {
        nameMonsterMap[name] = record;
      }
    }
    for (const [name, record] of Object.entries(history.nameMonsterMap)) {
      if (!(name in nameMonsterMap)) {
        nameMonsterMap[name] = record;
      }
    }
    return nameMonsterMap;
  },
  /**
   * 应用锄地导入数据：清空既有日期文件后重建索引与记录，并覆写历史状态
   * @param data 已通过校验的锄地数据体
   */
  applyChudiData = async (data: ChudiTransferData): Promise<void> => {
    const
      monsterService = createLocalForageMonsterService(),
      existingDates = await monsterService.listDates();
    await clearAllDates(monsterService, existingDates);
    await writeAllDates(monsterService, data);
    await saveNameMonsterMap(rebuildNameMonsterMap(data.history));
    await saveFormDefaults(data.history.formDefaults);
  },
  /**
   * 清空全部既有账号
   * @param service 账号存储服务
   * @param existingAccounts 既有账号记录
   */
  clearAllAccounts = async (
    service: ReturnType<typeof createLocalForageAccountService>,
    existingAccounts: AccountRecord[]
  ): Promise<void> => {
    const removeChain = existingAccounts.reduce(
      (chain: Promise<void>, account: AccountRecord) =>
        chain.then(async (): Promise<void> => {
          await service.removeAccount(account.id);
        }),
      Promise.resolve()
    );
    await removeChain;
  },
  /**
   * 串行写入导入账号（避免索引读-改-写并发竞态）
   * @param service 账号存储服务
   * @param accounts 导入的账号记录
   */
  addAllAccounts = async (
    service: ReturnType<typeof createLocalForageAccountService>,
    accounts: AccountRecord[]
  ): Promise<void> => {
    const addChain = accounts.reduce(
      (chain: Promise<void>, account: AccountRecord) =>
        chain.then(async (): Promise<void> => {
          await service.addAccount(account);
        }),
      Promise.resolve()
    );
    await addChain;
  },
  /**
   * 应用呱唧地导入数据：清空既有账号后写入导入记录
   * @param data 已通过校验的呱唧地数据体
   */
  applyGuajidiData = async (data: GuajidiTransferData): Promise<void> => {
    const
      accountService = createLocalForageAccountService(),
      existingAccounts = await accountService.listAccounts();
    await clearAllAccounts(accountService, existingAccounts);
    await addAllAccounts(accountService, data.accounts);
  };

// #endregion

export { applyChudiData, applyGuajidiData };
