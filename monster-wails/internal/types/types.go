// Package types 定义 Monster 桌面端全局数据模型与常量。
// 模型与 React 版 src/types/App.d.ts、src/configs/const.ts 一一对应。
package types

// #region 怪物类型与高亮规则枚举

// MonsterType 怪物类型（小怪 / 精英怪）
type MonsterType string

const (
	// MonsterTypeDefault 小怪
	MonsterTypeDefault MonsterType = "小怪"
	// MonsterTypeElite 精英怪
	MonsterTypeElite MonsterType = "精英怪"
)

// HighlightRule 额外信息高亮规则
type HighlightRule string

const (
	// HighlightRuleNone 不高亮（空值）
	HighlightRuleNone HighlightRule = ""
	// HighlightRuleToday 当天起每隔 1 天
	HighlightRuleToday HighlightRule = "today"
	// HighlightRuleTomorrow 次日起每隔 1 天
	HighlightRuleTomorrow HighlightRule = "tomorrow"
	// HighlightRuleWeekday 每周指定星期
	HighlightRuleWeekday HighlightRule = "weekday"
)

// #endregion

// #region 业务常量（与前端 configs/const.ts 对齐）

const (
	// DefaultMonsterCountLimit 小怪数量上限
	DefaultMonsterCountLimit = 2000
	// EliteMonsterCountLimit 精英怪数量上限
	EliteMonsterCountLimit = 400
	// DayBoundaryHour 日界小时：凌晨 4 点作为一天分割线
	DayBoundaryHour = 4
	// HighlightIntervalDays 高亮间隔天数（每隔 1 天高亮一次）
	HighlightIntervalDays = 2
	// UIDLength uid 位数（9 位数字）
	UIDLength = 9
)

// #endregion

// #region 怪物记录

// Monster 单条怪物击杀记录
type Monster struct {
	// ID 记录唯一标识（uuid）
	ID string `json:"id"`
	// Name 怪物名称
	Name string `json:"name"`
	// Count 击杀数量
	Count int `json:"count"`
	// Type 怪物类型
	Type MonsterType `json:"type"`
	// IsInCurrentWorld 是否在本世界
	IsInCurrentWorld bool `json:"isInCurrentWorld"`
	// Time 记录时间戳（毫秒）
	Time int64 `json:"time"`
	// UsedTime 击杀用时（毫秒，0 表示不计用时）
	UsedTime int64 `json:"usedTime"`
}

// MonsterFormValues 怪物表单提交值（数量在表单阶段为字符串）
type MonsterFormValues struct {
	// Name 怪物名称
	Name string `json:"name"`
	// Count 怪物数量（字符串，入库前转 int）
	Count string `json:"count"`
	// Type 怪物类型
	Type MonsterType `json:"type"`
	// IsInCurrentWorld 是否在本世界
	IsInCurrentWorld bool `json:"isInCurrentWorld"`
}

// #endregion

// #region 历史与级联默认值

// MonsterHistoryRecord 名称与怪物属性的绑定记录
type MonsterHistoryRecord struct {
	// Type 怪物类型
	Type MonsterType `json:"type"`
	// Counts 该名称的数量选择历史（去重，最近使用在前）
	Counts []string `json:"counts"`
}

// NameMonsterMap 名称到怪物属性的映射。
// 注意：JSON 对象本身无序，最近使用顺序通过 NameOrder 单独持久化。
type NameMonsterMap map[string]MonsterHistoryRecord

// FormDefaults 表单级联默认值配置
type FormDefaults struct {
	// CountByName 名称到默认数量的映射
	CountByName map[string]string `json:"countByName"`
	// NameByType 类型到默认名称的映射
	NameByType map[MonsterType]string `json:"nameByType"`
}

// DishItem 可点菜配置项（页面 Tag 仅展示 label，截图时展示 label/monsterName 方便定位消除）
type DishItem struct {
	// ID 唯一标识
	ID string `json:"id"`
	// Type 所属怪物类型（决定展示在哪张统计卡片）
	Type MonsterType `json:"type"`
	// Label 展示名称
	Label string `json:"label"`
	// MonsterName 对应主页面怪物名称
	MonsterName string `json:"monsterName"`
}

// HistoryState 历史模块完整状态（名称映射 + 键序 + 级联默认值 + 可点菜配置）
type HistoryState struct {
	// NameMonsterMap 名称到属性的映射
	NameMonsterMap NameMonsterMap `json:"nameMonsterMap"`
	// NameOrder 名称键序（即最近使用顺序，最近使用在前）
	NameOrder []string `json:"nameOrder"`
	// FormDefaults 级联默认值
	FormDefaults FormDefaults `json:"formDefaults"`
	// DishItems 可点菜配置列表
	DishItems []DishItem `json:"dishItems"`
	// DishRowTitle 截图中可点菜行的前缀字样（默认「可点菜」）
	DishRowTitle string `json:"dishRowTitle"`
}

// #endregion

// #region 账号记录

// AccountRecord 呱唧地账号记录
type AccountRecord struct {
	// ID 记录唯一标识（uuid）
	ID string `json:"id"`
	// UID 游戏 uid（9 位数字）
	UID string `json:"uid"`
	// AccountName 账号名
	AccountName string `json:"accountName"`
	// Account 账号（手机号或邮箱，展示时需脱敏）
	Account string `json:"account"`
	// Password 密码
	Password string `json:"password"`
	// ExtraInfo 额外信息（选填）
	ExtraInfo string `json:"extraInfo,omitempty"`
	// HighlightRule 额外信息高亮规则（选填）
	HighlightRule HighlightRule `json:"highlightRule,omitempty"`
	// HighlightWeekdays 高亮星期（0=周日 … 6=周六，仅 weekday 规则生效）
	HighlightWeekdays []int `json:"highlightWeekdays,omitempty"`
	// UpdatedAt 最近保存时间戳（高亮窗口锚点，毫秒）
	UpdatedAt int64 `json:"updatedAt,omitempty"`
}

// AccountFormValues 账号表单提交值
type AccountFormValues struct {
	// UID 游戏 uid（9 位数字）
	UID string `json:"uid"`
	// AccountName 账号名
	AccountName string `json:"accountName"`
	// Account 账号（手机号或邮箱）
	Account string `json:"account"`
	// Password 密码
	Password string `json:"password"`
	// ExtraInfo 额外信息（选填）
	ExtraInfo string `json:"extraInfo"`
	// HighlightRule 高亮规则（选填）
	HighlightRule HighlightRule `json:"highlightRule"`
	// HighlightWeekdays 高亮星期
	HighlightWeekdays []int `json:"highlightWeekdays"`
}

// AccountView 账号卡片视图（脱敏账号 + 高亮判定结果，前端纯渲染）
type AccountView struct {
	// Record 原始记录（编辑回显用）
	Record AccountRecord `json:"record"`
	// MaskedAccount 脱敏后的账号
	MaskedAccount string `json:"maskedAccount"`
	// ExtraHighlighted 额外信息当前是否命中高亮规则
	ExtraHighlighted bool `json:"extraHighlighted"`
}

// #endregion

// #region 级联与统计视图

// CascadeResult 级联取值结果（含 toast 文案，前端直接展示）
type CascadeResult struct {
	// Name 级联后的怪物名称
	Name string `json:"name"`
	// Count 级联后的怪物数量
	Count string `json:"count"`
	// Type 级联后的怪物类型（名称选中场景回填）
	Type MonsterType `json:"type"`
	// ToastText 级联回填提示（空串表示无需提示）
	ToastText string `json:"toastText"`
}

// CountCardData 单张统计卡片的完整展示数据
type CountCardData struct {
	// Title 卡片标题（怪物类型）
	Title string `json:"title"`
	// Count 当前累计数量
	Count int `json:"count"`
	// Limit 数量上限
	Limit int `json:"limit"`
	// ProgressText 进度文本（如 62/400，点击复制）
	ProgressText string `json:"progressText"`
	// Active 表单是否命中本卡片（类型匹配且名称非空且数量 > 0）
	Active bool `json:"active"`
	// RemainingText 剩余数量文案
	RemainingText string `json:"remainingText"`
	// CarText 车数预估文案（未命中时为空串）
	CarText string `json:"carText"`
	// LimitWarningText 上限预警文案（已上限 / 下一车上限；未命中或余量充足时为空串）
	LimitWarningText string `json:"limitWarningText"`
	// InWorldNames 本世界已有的该类型怪物名称列表
	InWorldNames []string `json:"inWorldNames"`
	// NotInWorldText 「本世界已无」完整文案
	NotInWorldText string `json:"notInWorldText"`
}

// SummaryResult 统计摘要（精英怪 + 小怪两张卡片）
type SummaryResult struct {
	// Elite 精英怪卡片
	Elite CountCardData `json:"elite"`
	// Default 小怪卡片
	Default CountCardData `json:"default"`
}

// SummaryFormQuery 统计摘要的表单查询条件（结构体传参，避免绑定方法参数过多）
type SummaryFormQuery struct {
	// FormType 表单怪物类型
	FormType MonsterType `json:"formType"`
	// FormName 表单怪物名称
	FormName string `json:"formName"`
	// FormCount 表单怪物数量
	FormCount int `json:"formCount"`
}

// #endregion

// #region 计时器

// TimerMode 计时器运行模式
type TimerMode string

const (
	// TimerModeIdle 空闲
	TimerModeIdle TimerMode = "idle"
	// TimerModeRunning 运行中
	TimerModeRunning TimerMode = "running"
	// TimerModePaused 已暂停
	TimerModePaused TimerMode = "paused"
)

// TimerState 计时器状态快照
type TimerState struct {
	// Mode 当前模式
	Mode TimerMode `json:"mode"`
	// ElapsedMs 快照时刻的已运行毫秒数
	ElapsedMs int64 `json:"elapsedMs"`
	// SnapshotAt 快照生成时刻（Unix 毫秒），前端据此插值显示
	SnapshotAt int64 `json:"snapshotAt"`
}

// TimerRuntimeState 计时器运行时状态（主进程持久化，供浮窗进程同步与存活检测）
type TimerRuntimeState struct {
	TimerState
	// HeartbeatAt 主进程心跳时间戳（Unix 毫秒）
	HeartbeatAt int64 `json:"heartbeatAt"`
	// FormSnapshot 当前表单快照（浮窗展示名称与数量用，nil 表示未同步）
	FormSnapshot *MonsterFormValues `json:"formSnapshot,omitempty"`
	// ActiveDate 前端当前选中的游戏日期（快捷键结束记录落库日期）
	ActiveDate string `json:"activeDate,omitempty"`
}

// #endregion

// #region 记录操作结果

// RecordResult 新增/更新怪物记录后的返回（记录 + 最新历史 + 提示文案）
type RecordResult struct {
	// Monster 落库后的记录
	Monster Monster `json:"monster"`
	// History 最新历史状态
	History HistoryState `json:"history"`
	// Message 操作成功提示文案
	Message string `json:"message"`
}

// #endregion
