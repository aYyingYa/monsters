import { parseEnvelope, throwInvalid } from "./guards";
import type { GuajidiTransferData } from "./types";
import { parseAccount } from "./parseRecords";
import { TRANSFER_KIND_GUAJIDI } from "../../configs";

// #region 呱唧地数据体解析

const
  /**
   * 解析呱唧地导入文件文本（含信封与数据体完整校验）
   * @param text 文件文本内容
   * @returns 校验后的呱唧地数据体
   */
  parseGuajidiTransferText = (text: string): GuajidiTransferData => {
    const
      data = parseEnvelope(text, TRANSFER_KIND_GUAJIDI),
      rawAccounts: unknown = data.accounts;
    if (!Array.isArray(rawAccounts)) {
      return throwInvalid("accounts 必须是数组");
    }
    return {
      accounts: rawAccounts.map((account, index) => parseAccount(account, `accounts[${index}]`)),
    };
  };

// #endregion

export { parseGuajidiTransferText };
