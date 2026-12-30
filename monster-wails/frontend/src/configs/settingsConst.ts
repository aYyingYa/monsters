// #region 设置页、关闭行为与表格筛选常量

export const
  /** 主窗口关闭按钮行为选项 */
  CLOSE_ACTION_OPTIONS: { label: string; value: "tray" | "quit" }[] = [
    { label: "隐藏至托盘", value: "tray" },
    { label: "直接关闭", value: "quit" },
  ],
  /** 关闭确认弹窗取消按钮文案 */
  CLOSE_MODAL_CANCEL_TEXT = "取消",
  /** 关闭确认弹窗确定按钮文案 */
  CLOSE_MODAL_CONFIRM_TEXT = "确定",
  /** 关闭确认弹窗说明文案 */
  CLOSE_MODAL_CONTENT = "请选择关闭主窗口后的行为（隐藏至托盘后，浮窗、计时与全局快捷键仍将继续运行）：",
  /** 关闭确认弹窗记住选择复选框文案 */
  CLOSE_MODAL_REMEMBER_LABEL = "记住选择，下次不再询问",
  /** 关闭确认弹窗标题 */
  CLOSE_MODAL_TITLE = "关闭 Monster 怪物计数器",
  /** 默认系统通知横幅自动收起时长（毫秒） */
  DEFAULT_NOTIFY_DURATION_MS = 800,
  /** 主进程推送采集帧捕获节拍的事件名（与 Go 侧 frame_emitter.go 常量一致） */
  EVENT_CAPTURE_FRAME_TICK = "app:capture-frame-tick",
  /** 请求前端弹出关闭行为确认框的事件名（与 Go 侧一致） */
  EVENT_CLOSE_REQUESTED = "app:close-requested",
  /** 快捷键切换是否在本世界后同步表单的事件名（与 Go 侧一致） */
  EVENT_WORLD_TOGGLED = "app:world-toggled",
  /** 采集帧画布 CSS 高度（像素，与原浮窗一致） */
  FRAME_CAPTURE_CSS_HEIGHT = 240,
  /** 采集帧画布 CSS 宽度（像素，与原浮窗一致） */
  FRAME_CAPTURE_CSS_WIDTH = 340,
  /** 采集帧画布像素倍率（提高 GameCast 显示清晰度） */
  FRAME_CAPTURE_PIXEL_RATIO = 2,
  /** 采集帧推送失败日志节流间隔（毫秒） */
  FRAME_ERROR_LOG_THROTTLE_MS = 5000,
  /** 采集帧直出设置状态轮询间隔（毫秒，供设置页改动或外部修改设置后自动启停） */
  FRAME_SETTINGS_POLL_INTERVAL_MS = 2000,
  /** 筛选确认按钮文案 */
  FILTER_CONFIRM_TEXT = "确定",
  /** 筛选重置按钮文案 */
  FILTER_RESET_TEXT = "重置",
  /** 系统通知横幅自动收起最长时长（毫秒） */
  MAX_NOTIFY_DURATION_MS = 10000,
  /** 系统通知横幅自动收起最短时长（毫秒） */
  MIN_NOTIFY_DURATION_MS = 100,
  /** 表格名称筛选输入占位提示 */
  NAME_FILTER_PLACEHOLDER = "输入名称关键字",
  /** 系统通知横幅自动收起时长调节步长（毫秒） */
  NOTIFY_DURATION_STEP_MS = 100,
  /** 设置页-关闭按钮行为标签 */
  SETTINGS_CLOSE_ACTION_LABEL = "关闭按钮行为",
  /** 设置页-关闭行为补充说明 */
  SETTINGS_CLOSE_EXTRA = "未开启「记住选择」时，每次点击主窗口关闭按钮都会弹出行为选择；隐藏至托盘后可通过托盘图标恢复主窗口",
  /** 设置页-记住关闭行为开关标签 */
  SETTINGS_CLOSE_REMEMBER_LABEL = "记住选择",
  /** 设置页-应用帧直出开关标签 */
  SETTINGS_FRAME_STREAM_LABEL = "应用帧直出（透明 RGBA 帧供 GameCast 采集）",
  /** 设置页-浮窗鼠标穿透开关标签 */
  SETTINGS_FLOATING_CLICK_THROUGH_LABEL = "鼠标穿透",
  /** 设置页-浮窗模式补充说明 */
  SETTINGS_FLOATING_EXTRA = "开启后显示独立置顶小窗（不重启主程序），可按住左键拖动；穿透开启后原浮窗含分层样式不被 WGC 句柄采集，外部采集请开启「应用帧直出」并在 GameCast 采集模式选「应用帧直出」",
  /** 设置页-浮窗模式开关标签 */
  SETTINGS_FLOATING_LABEL = "浮窗模式",
  /** 设置页-浮窗位置重置成功提示 */
  SETTINGS_FLOATING_RESET_SUCCESS = "浮窗位置已重置",
  /** 设置页-浮窗重置位置按钮文案 */
  SETTINGS_FLOATING_RESET_TEXT = "重置浮窗位置",
  /** 设置页-暂停继续快捷键标签 */
  SETTINGS_HOTKEY_PAUSE_LABEL = "暂停 / 继续",
  /** 重置计时常量名 */
  SETTINGS_HOTKEY_RESET_LABEL = "重置计时",
  /** 设置页-清除绑定悬浮提示 */
  SETTINGS_HOTKEY_CLEAR_TITLE = "右键清除绑定",
  /** 设置页-录制按钮初始文案 */
  SETTINGS_HOTKEY_RECORD_TEXT = "点击录制",
  /** 设置页-录制中提示文案 */
  SETTINGS_HOTKEY_RECORDING_TEXT = "按下快捷键…",
  /** 设置页-开始计时快捷键标签 */
  SETTINGS_HOTKEY_START_LABEL = "开始计时",
  /** 设置页-结束记录快捷键标签 */
  SETTINGS_HOTKEY_STOP_LABEL = "结束并记录",
  /** 设置页-切换是否本世界快捷键标签 */
  SETTINGS_HOTKEY_WORLD_LABEL = "切换是否本世界",
  /** 设置页-切换主窗口显示/隐藏快捷键标签 */
  SETTINGS_HOTKEY_TOGGLE_MAIN_LABEL = "显示 / 隐藏主窗口",
  /** 设置页-通知显示时长补充说明 */
  SETTINGS_NOTIFY_DURATION_EXTRA = "横幅自动收起时间（仅 Windows 生效），范围 100~10000ms",
  /** 设置页-通知显示时长标签 */
  SETTINGS_NOTIFY_DURATION_LABEL = "通知显示时长",
  /** 设置页-通知显示时长单位 */
  SETTINGS_NOTIFY_DURATION_UNIT = "ms",
  /** 设置页-快捷键操作通知开关标签 */
  SETTINGS_NOTIFY_HOTKEY_LABEL = "快捷键操作反馈",
  /** 设置页-达到上限通知开关标签 */
  SETTINGS_NOTIFY_LIMIT_LABEL = "达到上限提醒",
  /** 设置页-计时结束通知开关标签 */
  SETTINGS_NOTIFY_TIMER_END_LABEL = "计时结束",
  /** 设置页标题 */
  SETTINGS_PAGE_TITLE = "设置",
  /** 设置页-可点菜配置区块标题 */
  SETTINGS_SECTION_DISH = "可点菜配置",
  /** 默认可点菜行前缀字样 */
  DEFAULT_DISH_ROW_TITLE = "可点菜",
  /** 可点菜行字样输入标签 */
  DISH_ROW_TITLE_LABEL = "可点菜字样",
  /** 可点菜行字样输入占位 */
  DISH_ROW_TITLE_PLACEHOLDER = "可点菜",
  /** 可点菜配置弹窗标题后缀 */
  DISH_EDITOR_TITLE_SUFFIX = "可点菜配置",
  /** 可点菜展示名称输入占位 */
  DISH_LABEL_PLACEHOLDER = "展示名称（如：太子）",
  /** 可点菜对应怪物名称输入占位 */
  DISH_MONSTER_PLACEHOLDER = "对应怪物名称（如：雷火太子）",
  /** 添加可点菜按钮文案 */
  DISH_ADD_BUTTON_TEXT = "添加可点菜",
  /** 可点菜保存按钮文案 */
  DISH_SAVE_BUTTON_TEXT = "保存",
  /** 可点菜保存成功提示 */
  DISH_SAVE_SUCCESS_MESSAGE = "可点菜配置已保存",
  /** 可点菜配置说明 */
  DISH_EDITOR_EXTRA = "页面卡片不展示可点菜；点击截图时，在「本世界已无」上方附带该类型可点菜 Tag（仅展示名称；对应怪物名用于定位消除）",
  /** 设置页-关闭行为区块标题 */
  SETTINGS_SECTION_CLOSE = "关闭行为",
  /** 设置页-快捷键区块标题 */
  SETTINGS_SECTION_HOTKEY = "全局快捷键",
  /** 设置页-通知区块标题 */
  SETTINGS_SECTION_NOTIFY = "系统通知",
  /** 设置页-窗口区块标题 */
  SETTINGS_SECTION_WINDOW = "窗口",
  /** 设置页-版本号前缀 */
  SETTINGS_VERSION_PREFIX = "版本 ";

// #endregion
