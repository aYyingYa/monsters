// Package transfer 提供配置数据的导入导出交换格式：序列化导出信封、解析校验导入文件。
// 交换格式与前端（浏览器版 / Wails 版）完全一致，支持跨端迁移数据。
package transfer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"monster-wails/internal/types"
)

// #region 常量

const (
	// 日期键格式：YYYY-MM-DD
	datePatternText = `^\d{4}-\d{2}-\d{2}$`
	// 导出文件名时间戳布局（本地时间）
	fileTimestampLayout = "20060102-150405"
	// 导出文件名后缀
	fileExtension = ".json"
)

// datePattern 日期键正则（通过后再用 time.Parse 校验真实日期）
var datePattern = regexp.MustCompile(datePatternText)

// #endregion

// #region 序列化

// buildBundleBytes 将数据体装入信封并序列化为带缩进的 JSON（保留中文等非 ASCII 字符）
func buildBundleBytes(kind string, data any, exportedAt int64) ([]byte, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("序列化导出数据失败: %w", err)
	}
	bundle := types.TransferBundle{
		App:        types.TransferAppName,
		Data:       raw,
		ExportedAt: exportedAt,
		Kind:       kind,
		Version:    types.TransferFormatVersion,
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(bundle); err != nil {
		return nil, fmt.Errorf("序列化导出文件失败: %w", err)
	}
	return buffer.Bytes(), nil
}

// MarshalChudi 序列化锄地导出文件内容
func MarshalChudi(data types.ChudiTransferData, exportedAt time.Time) ([]byte, error) {
	return buildBundleBytes(types.TransferKindChudi, data, exportedAt.UnixMilli())
}

// MarshalGuajidi 序列化呱唧地导出文件内容
func MarshalGuajidi(data types.GuajidiTransferData, exportedAt time.Time) ([]byte, error) {
	return buildBundleBytes(types.TransferKindGuajidi, data, exportedAt.UnixMilli())
}

// #endregion

// #region 信封解析

// kindLabel 数据域中文标签（错误提示与文件名用）
func kindLabel(kind string) string {
	switch kind {
	case types.TransferKindChudi:
		return "锄地"
	case types.TransferKindGuajidi:
		return "呱唧地"
	default:
		return "未知"
	}
}

// parseEnvelope 解析并校验信封（应用标识、数据域、格式版本），数据体解组到 target
func parseEnvelope(raw []byte, expectedKind string, target any) error {
	var bundle types.TransferBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return errors.New("文件解析失败：不是有效的 JSON")
	}
	if bundle.App != types.TransferAppName {
		return errors.New("文件解析失败：不是 Monster 导出文件")
	}
	if bundle.Kind != expectedKind {
		return fmt.Errorf("文件类型不匹配：该文件是「%s」数据，请在对应页面导入", kindLabel(bundle.Kind))
	}
	if bundle.Version != types.TransferFormatVersion {
		return fmt.Errorf("文件版本不受支持（当前支持 v%d）", types.TransferFormatVersion)
	}
	if len(bundle.Data) == 0 {
		return errors.New("文件内容校验失败：data 缺失")
	}
	if err := json.Unmarshal(bundle.Data, target); err != nil {
		return fmt.Errorf("文件内容校验失败：%w", err)
	}
	return nil
}

// #endregion

// #region 锄地数据校验与规范化

// isValidDate 校验 YYYY-MM-DD 格式与真实日期
func isValidDate(date string) bool {
	if !datePattern.MatchString(date) {
		return false
	}
	_, err := time.ParseInLocation("2006-01-02", date, time.Local)
	return err == nil
}

// validateMonster 校验单条怪物记录的语义约束
func validateMonster(monster *types.Monster, date string, index int) error {
	path := fmt.Sprintf("files.%s[%d]", date, index)
	if strings.TrimSpace(monster.ID) == "" || strings.TrimSpace(monster.Name) == "" {
		return fmt.Errorf("文件内容校验失败：%s.id 或 name 缺失或为空", path)
	}
	if monster.Count < 0 {
		return fmt.Errorf("文件内容校验失败：%s.count 必须是非负整数", path)
	}
	if monster.Type != types.MonsterTypeDefault && monster.Type != types.MonsterTypeElite {
		return fmt.Errorf("文件内容校验失败：%s.type 取值非法", path)
	}
	if monster.Time < 0 || monster.UsedTime < 0 {
		return fmt.Errorf("文件内容校验失败：%s.time 或 usedTime 必须是非负数字", path)
	}
	return nil
}

// normalizeHistory 清洗历史状态：丢弃无 counts 的脏记录、对齐键序、初始化空映射、校验类型键
func normalizeHistory(state *types.HistoryState) error {
	if state.NameMonsterMap == nil {
		state.NameMonsterMap = types.NameMonsterMap{}
	}
	for name, record := range state.NameMonsterMap {
		if record.Counts == nil {
			delete(state.NameMonsterMap, name)
			continue
		}
		if record.Type != types.MonsterTypeDefault && record.Type != types.MonsterTypeElite {
			return fmt.Errorf("文件内容校验失败：history.nameMonsterMap.%s.type 取值非法", name)
		}
	}
	// 键序对齐：仅保留仍存在名称；映射中遗漏的补到末尾（Go 映射无序，跨端迁移以 nameOrder 为准）
	aligned := make([]string, 0, len(state.NameMonsterMap))
	for _, name := range state.NameOrder {
		if _, ok := state.NameMonsterMap[name]; ok {
			aligned = append(aligned, name)
		}
	}
	for name := range state.NameMonsterMap {
		exists := false
		for _, item := range aligned {
			if item == name {
				exists = true
				break
			}
		}
		if !exists {
			aligned = append(aligned, name)
		}
	}
	state.NameOrder = aligned
	if state.FormDefaults.CountByName == nil {
		state.FormDefaults.CountByName = map[string]string{}
	}
	if state.FormDefaults.NameByType == nil {
		state.FormDefaults.NameByType = map[types.MonsterType]string{}
	}
	for monsterType := range state.FormDefaults.NameByType {
		if monsterType != types.MonsterTypeDefault && monsterType != types.MonsterTypeElite {
			return fmt.Errorf("文件内容校验失败：history.formDefaults.nameByType 存在非法类型键「%s」", monsterType)
		}
	}
	return nil
}

// NormalizeChudi 校验并规范化锄地数据（Parse 与 Apply 共用，Apply 侧防御二次校验）
func NormalizeChudi(data *types.ChudiTransferData) error {
	dateSeen := map[string]struct{}{}
	merged := make([]string, 0, len(data.Dates))
	for _, date := range data.Dates {
		if !isValidDate(date) {
			return errors.New("文件内容校验失败：dates 必须是 YYYY-MM-DD 日期数组")
		}
		if _, ok := dateSeen[date]; !ok {
			dateSeen[date] = struct{}{}
			merged = append(merged, date)
		}
	}
	for date, monsters := range data.Files {
		if !isValidDate(date) {
			return fmt.Errorf("文件内容校验失败：files 存在非法日期键「%s」", date)
		}
		if _, ok := dateSeen[date]; !ok {
			dateSeen[date] = struct{}{}
			merged = append(merged, date)
		}
		for index := range monsters {
			if err := validateMonster(&monsters[index], date, index); err != nil {
				return err
			}
		}
	}
	// 索引与文件键取并集去重排序，避免导出端索引缺漏导致数据不可见
	sort.Strings(merged)
	data.Dates = merged
	return normalizeHistory(&data.History)
}

// ParseChudi 解析锄地导入文件内容（含信封与数据体完整校验）
func ParseChudi(raw []byte) (types.ChudiTransferData, error) {
	var data types.ChudiTransferData
	if err := parseEnvelope(raw, types.TransferKindChudi, &data); err != nil {
		return types.ChudiTransferData{}, err
	}
	if err := NormalizeChudi(&data); err != nil {
		return types.ChudiTransferData{}, err
	}
	return data, nil
}

// #endregion

// #region 呱唧地数据校验与规范化

// NormalizeGuajidi 校验并规范化呱唧地数据（Parse 与 Apply 共用）
func NormalizeGuajidi(data *types.GuajidiTransferData) error {
	for index := range data.Accounts {
		account := &data.Accounts[index]
		path := fmt.Sprintf("accounts[%d]", index)
		if strings.TrimSpace(account.ID) == "" {
			return fmt.Errorf("文件内容校验失败：%s.id 缺失或为空", path)
		}
		if strings.TrimSpace(account.UID) == "" {
			return fmt.Errorf("文件内容校验失败：%s.uid 缺失或为空", path)
		}
		if strings.TrimSpace(account.AccountName) == "" {
			return fmt.Errorf("文件内容校验失败：%s.accountName 缺失或为空", path)
		}
		if strings.TrimSpace(account.Account) == "" {
			return fmt.Errorf("文件内容校验失败：%s.account 缺失或为空", path)
		}
		if strings.TrimSpace(account.Password) == "" {
			return fmt.Errorf("文件内容校验失败：%s.password 缺失或为空", path)
		}
		if account.HighlightRule != "" && account.HighlightRule != types.HighlightRuleToday &&
			account.HighlightRule != types.HighlightRuleTomorrow && account.HighlightRule != types.HighlightRuleWeekday {
			return fmt.Errorf("文件内容校验失败：%s.highlightRule 取值非法", path)
		}
		for _, weekday := range account.HighlightWeekdays {
			if weekday < 0 || weekday > 6 {
				return fmt.Errorf("文件内容校验失败：%s.highlightWeekdays 必须是 0-6 的整数数组", path)
			}
		}
		if account.UpdatedAt < 0 {
			return fmt.Errorf("文件内容校验失败：%s.updatedAt 必须是非负数字", path)
		}
	}
	return nil
}

// ParseGuajidi 解析呱唧地导入文件内容（含信封与数据体完整校验）
func ParseGuajidi(raw []byte) (types.GuajidiTransferData, error) {
	var data types.GuajidiTransferData
	if err := parseEnvelope(raw, types.TransferKindGuajidi, &data); err != nil {
		return types.GuajidiTransferData{}, err
	}
	if err := NormalizeGuajidi(&data); err != nil {
		return types.GuajidiTransferData{}, err
	}
	return data, nil
}

// #endregion

// #region 文件名与数据概况

// SuggestFileName 生成导出文件名（如 monster-锄地-20261210-153045.json）
func SuggestFileName(kind string, exportedAt time.Time) string {
	return fmt.Sprintf("monster-%s-%s%s", kindLabel(kind), exportedAt.Format(fileTimestampLayout), fileExtension)
}

// SummarizeChudi 生成锄地导入确认弹窗的数据概况
func SummarizeChudi(data types.ChudiTransferData) string {
	totalMonsters := 0
	for _, monsters := range data.Files {
		totalMonsters += len(monsters)
	}
	return fmt.Sprintf("共 %d 个日期文件、%d 条怪物记录、%d 条名称历史",
		len(data.Dates), totalMonsters, len(data.History.NameOrder))
}

// SummarizeGuajidi 生成呱唧地导入确认弹窗的数据概况
func SummarizeGuajidi(data types.GuajidiTransferData) string {
	return fmt.Sprintf("共 %d 个账号", len(data.Accounts))
}

// #endregion
