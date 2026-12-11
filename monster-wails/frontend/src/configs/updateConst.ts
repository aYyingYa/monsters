// #region 自动更新事件与界面文案常量

export const
  /** 启动自动检查发现新版本事件名（与 Go 侧一致） */
  EVENT_UPDATE_AVAILABLE = "app:update-available",
  /** 更新包下载进度事件名（与 Go 侧一致） */
  EVENT_UPDATE_PROGRESS = "app:update-progress",
  /** 前端手动检查触发更新弹窗的窗口事件名 */
  MANUAL_UPDATE_CHECK_EVENT = "monster:manual-update-check",
  /** 设置页-关于与更新区块标题 */
  SETTINGS_SECTION_UPDATE = "关于与更新",
  /** 设置页-启动自动检查开关标签 */
  SETTINGS_AUTO_CHECK_UPDATE_LABEL = "启动时自动检查更新",
  /** 设置页-手动检查按钮文案 */
  SETTINGS_CHECK_UPDATE_BUTTON = "检查更新",
  /** 设置页-更新功能补充说明 */
  SETTINGS_UPDATE_EXTRA = "静默检查 Gitee Releases；发现新版本时弹窗提示，支持一键下载校验、替换并重启",
  /** 手动检查已是最新提示 */
  UPDATE_UP_TO_DATE_MESSAGE = "当前已是最新版本",
  /** 更新弹窗标题前缀 */
  UPDATE_MODAL_TITLE_PREFIX = "发现新版本",
  /** 更新弹窗忽略版本按钮 */
  UPDATE_IGNORE_TEXT = "忽略此版本",
  /** 更新弹窗稍后提醒按钮 */
  UPDATE_LATER_TEXT = "稍后提醒",
  /** 更新弹窗立即更新按钮 */
  UPDATE_NOW_TEXT = "立即更新",
  /** 更新弹窗前往下载按钮 */
  UPDATE_OPEN_DOWNLOAD_PAGE_TEXT = "前往下载",
  /** 更新弹窗下载中按钮文案 */
  UPDATE_DOWNLOADING_TEXT = "正在更新…",
  /** 更新弹窗下载进度提示 */
  UPDATE_PROGRESS_HINT = "正在下载并校验更新包，完成后将自动重启应用…",
  /** 更新弹窗发布日期前缀 */
  UPDATE_PUBLISHED_PREFIX = "发布于 ",
  /** 更新弹窗忽略成功提示 */
  UPDATE_IGNORE_SUCCESS_MESSAGE = "已忽略该版本，启动时将不再提示",
  /** 更新弹窗无更新日志占位 */
  UPDATE_EMPTY_NOTES_TEXT = "暂无更新说明";

// #endregion
