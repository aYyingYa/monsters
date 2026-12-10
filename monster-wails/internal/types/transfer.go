package types

import "encoding/json"

// #region 导入导出常量

const (
	// TransferAppName 导出文件应用标识（校验文件归属）
	TransferAppName = "monster"
	// TransferKindChudi 数据域：锄地
	TransferKindChudi = "chudi"
	// TransferKindGuajidi 数据域：呱唧地
	TransferKindGuajidi = "guajidi"
	// TransferFormatVersion 交换格式版本（导入时强校验，当前仅支持 v1）
	TransferFormatVersion = 1
)

// #endregion

// #region 导出文件信封与数据体

// TransferBundle 导出文件统一信封（与前端交换格式一致）
type TransferBundle struct {
	// App 应用标识，固定为 monster
	App string `json:"app"`
	// Kind 数据域类型
	Kind string `json:"kind"`
	// Version 格式版本
	Version int `json:"version"`
	// ExportedAt 导出时间戳（Unix 毫秒）
	ExportedAt int64 `json:"exportedAt"`
	// Data 数据体（按 Kind 解析为 ChudiTransferData 或 GuajidiTransferData）
	Data json.RawMessage `json:"data"`
}

// ChudiTransferData 锄地导出数据体
type ChudiTransferData struct {
	// Dates 日期索引（YYYY-MM-DD）
	Dates []string `json:"dates"`
	// Files 日期到怪物记录的映射
	Files map[string][]Monster `json:"files"`
	// History 名称历史与级联默认值
	History HistoryState `json:"history"`
}

// GuajidiTransferData 呱唧地导出数据体
type GuajidiTransferData struct {
	// Accounts 账号记录数组
	Accounts []AccountRecord `json:"accounts"`
}

// #endregion

// #region 导入预览

// ChudiImportPreview 锄地导入预览（解析校验通过后的确认信息）
type ChudiImportPreview struct {
	// Canceled 用户取消文件选择
	Canceled bool `json:"canceled"`
	// Data 校验后的导入数据（确认后原样回传 ApplyChudiImport）
	Data ChudiTransferData `json:"data"`
	// Summary 数据概况文案（确认弹窗展示）
	Summary string `json:"summary"`
}

// GuajidiImportPreview 呱唧地导入预览（解析校验通过后的确认信息）
type GuajidiImportPreview struct {
	// Canceled 用户取消文件选择
	Canceled bool `json:"canceled"`
	// Data 校验后的导入数据（确认后原样回传 ApplyGuajidiImport）
	Data GuajidiTransferData `json:"data"`
	// Summary 数据概况文案（确认弹窗展示）
	Summary string `json:"summary"`
}

// #endregion
