// #region 自动更新类型（与 Go internal/updater.UpdateInfo 对应）

/** 更新检查结果 */
export interface UpdateInfo {
  /** 是否存在新版本 */
  hasUpdate: boolean;
  /** 当前应用版本号 */
  currentVersion: string;
  /** 远端最新版本标签 */
  latestVersion: string;
  /** Release 标题 */
  releaseName: string;
  /** 当前版本到目标版本之间的累计更新日志（Markdown） */
  releaseNotes: string;
  /** 发布时间 */
  publishedAt: string;
  /** 当前平台更新包文件名 */
  assetName: string;
  /** 更新包下载地址 */
  downloadUrl: string;
  /** SHA256 校验文件下载地址 */
  checksumsUrl: string;
  /** Release 网页地址（手动下载兜底） */
  releasePageUrl: string;
  /** 当前运行形态是否支持自动替换重启 */
  canAutoApply: boolean;
}

// #endregion
