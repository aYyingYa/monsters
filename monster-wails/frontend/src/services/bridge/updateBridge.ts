import type { UpdateInfo } from "../../types/App";
import { getBindings } from "./bindings";

// #region 自动更新桥接

/**
 * 检查更新
 * @param manual true 为手动检查（忽略「忽略此版本」限制），false 为启动静默检查
 * @returns 更新检查结果
 */
export const checkForUpdate = (manual: boolean): Promise<UpdateInfo> =>
  getBindings().CheckForUpdate(manual),
  /**
   * 忽略指定版本（启动自动检查不再提示该版本）
   * @param version 版本标签（如 v1.3.0）
   */
  ignoreUpdateVersion = (version: string): Promise<void> =>
    getBindings().IgnoreUpdateVersion(version),
  /**
   * 下载最近一次检查到的更新包，校验通过后自动替换并重启应用
   */
  downloadAndApplyUpdate = (): Promise<void> =>
    getBindings().DownloadAndApplyUpdate();

// #endregion
