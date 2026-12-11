package transfer

import (
	"monster-wails/internal/domain"
	"monster-wails/internal/types"
)

// #region 导入合并（以本地已存在数据为主）

// MergeChudi 合并锄地导入数据与本地数据：
// 本地已存在的日期保留当前全部记录不覆盖，本地缺失的日期补充进来；名称历史按 MergeHistoryState 合并
func MergeChudi(
	localDates []string,
	localFiles map[string][]types.Monster,
	localHistory types.HistoryState,
	incoming types.ChudiTransferData,
) types.ChudiTransferData {
	existingDates := make(map[string]struct{}, len(localDates)+len(incoming.Dates))
	mergedDates := make([]string, 0, len(localDates)+len(incoming.Dates))
	mergedFiles := make(map[string][]types.Monster, len(localFiles)+len(incoming.Files))
	for _, date := range localDates {
		existingDates[date] = struct{}{}
		mergedDates = append(mergedDates, date)
	}
	for date, monsters := range localFiles {
		mergedFiles[date] = monsters
	}
	for _, date := range incoming.Dates {
		if _, exists := existingDates[date]; exists {
			continue
		}
		existingDates[date] = struct{}{}
		mergedDates = append(mergedDates, date)
		mergedFiles[date] = incoming.Files[date]
	}
	return types.ChudiTransferData{
		Dates:   mergedDates,
		Files:   mergedFiles,
		History: domain.MergeHistoryState(localHistory, incoming.History),
	}
}

// MergeGuajidi 合并呱唧地导入数据与本地账号（按 uid 去重，本地已存在的 uid 保留当前记录，缺失的补充）
func MergeGuajidi(localAccounts []types.AccountRecord, incoming types.GuajidiTransferData) types.GuajidiTransferData {
	seenUID := make(map[string]struct{}, len(localAccounts)+len(incoming.Accounts))
	merged := make([]types.AccountRecord, 0, len(localAccounts)+len(incoming.Accounts))
	for _, account := range localAccounts {
		seenUID[account.UID] = struct{}{}
		merged = append(merged, account)
	}
	for _, account := range incoming.Accounts {
		if _, exists := seenUID[account.UID]; exists {
			continue
		}
		seenUID[account.UID] = struct{}{}
		merged = append(merged, account)
	}
	return types.GuajidiTransferData{Accounts: merged}
}

// #endregion
