// Package storage 提供基于 JSON 文件的本地持久化，替代 React 版的 localForage。
// 目录结构（根目录为 os.UserConfigDir()/monster）：
//
//	dates.json            日期索引（字符串数组，升序）
//	file_YYYY-MM-DD.json  单个日期的怪物记录数组
//	history.json          名称历史映射 + 键序 + 级联默认值
//	accounts.json         账号记录数组
//	settings.json         应用设置（含浮窗坐标与穿透开关）
//	timer_state.json      计时器运行时状态与主进程心跳
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"monster-wails/internal/types"
)

// #region 常量与存储结构

const (
	// appDirName 应用配置目录名
	appDirName = "monster"
	// datesFileName 日期索引文件名
	datesFileName = "dates.json"
	// historyFileName 历史与级联默认值文件名
	historyFileName = "history.json"
	// accountsFileName 账号记录文件名
	accountsFileName = "accounts.json"
	// settingsFileName 应用设置文件名
	settingsFileName = "settings.json"
	// timerStateFileName 计时器运行时状态文件名（主进程与浮窗进程同步用）
	timerStateFileName = "timer_state.json"
	// monsterFilePrefix 单日怪物文件名前缀
	monsterFilePrefix = "file_"
	// jsonFileExt JSON 文件扩展名
	jsonFileExt = ".json"
	// filePerm 文件权限（仅当前用户可读写）
	filePerm = 0o600
	// dirPerm 目录权限（仅当前用户可访问）
	dirPerm = 0o700
	// renameMaxAttempts 原子替换最大尝试次数（覆盖并发读取与杀软扫描的短暂占用窗口）
	renameMaxAttempts = 10
	// renameRetryInterval 原子替换重试间隔
	renameRetryInterval = 5 * time.Millisecond
	// winErrSharingViolation Windows ERROR_SHARING_VIOLATION（另一进程以不兼容共享模式打开目标文件）
	winErrSharingViolation syscall.Errno = 32
	// winErrLockViolation Windows ERROR_LOCK_VIOLATION（目标文件存在冲突字节锁）
	winErrLockViolation syscall.Errno = 33
)

// Store JSON 文件存储。所有写操作先落临时文件再 rename，保证原子性。
type Store struct {
	// mu 读写互斥锁（桌面单实例，粒度从简）
	mu sync.RWMutex
	// rootDir 存储根目录
	rootDir string
}

// #endregion

// #region 构造与基础读写

// NewStore 创建存储实例；rootDir 为空时取系统用户配置目录下的 monster 目录
func NewStore(rootDir string) (*Store, error) {
	if rootDir == "" {
		configDir, err := os.UserConfigDir()
		if err != nil {
			return nil, fmt.Errorf("获取用户配置目录失败: %w", err)
		}
		rootDir = filepath.Join(configDir, appDirName)
	}
	if err := os.MkdirAll(rootDir, dirPerm); err != nil {
		return nil, fmt.Errorf("创建存储目录失败: %w", err)
	}
	return &Store{rootDir: rootDir}, nil
}

// monsterFilePath 拼接单日怪物文件路径
func (s *Store) monsterFilePath(date string) string {
	return filepath.Join(s.rootDir, monsterFilePrefix+date+jsonFileExt)
}

// readJSON 读取 JSON 文件；文件不存在时返回 nil（由调用方决定零值）
func readJSON[T any](path string) (*T, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败: %w", filepath.Base(path), err)
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", filepath.Base(path), err)
	}
	return &value, nil
}

// writeJSON 原子写入 JSON 文件（先写临时文件再 rename；并发读取占用时退避重试）
func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}
	tempPath := path + ".tmp"
	if err := os.WriteFile(tempPath, data, filePerm); err != nil {
		return fmt.Errorf("写入临时文件失败: %w", err)
	}
	if err := renameWithRetry(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("替换目标文件失败: %w", err)
	}
	return nil
}

// renameWithRetry 原子替换目标文件；Windows 下读取方 os.ReadFile 句柄未携带 FILE_SHARE_DELETE，
// MoveFileEx(REPLACE_EXISTING) 撞上读取窗口会返回共享/权限冲突，短暂退避等待读取句柄释放
func renameWithRetry(tempPath, targetPath string) error {
	var lastErr error
	for attempt := 0; attempt < renameMaxAttempts; attempt++ {
		if attempt > 0 {
			time.Sleep(renameRetryInterval)
		}
		err := os.Rename(tempPath, targetPath)
		if err == nil {
			return nil
		}
		if !isRetryableRenameError(err) {
			return err
		}
		lastErr = err
	}
	return lastErr
}

// isRetryableRenameError 判断替换失败是否为并发占用导致的可重试错误
func isRetryableRenameError(err error) bool {
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EBUSY) {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == winErrSharingViolation || errno == winErrLockViolation
	}
	return false
}

// #endregion

// #region 日期索引与怪物记录

// ListDates 返回全部日期索引（升序）
func (s *Store) ListDates() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dates, err := readJSON[[]string](filepath.Join(s.rootDir, datesFileName))
	if err != nil {
		return nil, err
	}
	if dates == nil {
		return []string{}, nil
	}
	return *dates, nil
}

// saveDates 覆写日期索引（自动去重升序）
func (s *Store) saveDates(dates []string) error {
	unique := make(map[string]struct{}, len(dates))
	ordered := make([]string, 0, len(dates))
	for _, date := range dates {
		if _, exists := unique[date]; exists {
			continue
		}
		unique[date] = struct{}{}
		ordered = append(ordered, date)
	}
	sort.Strings(ordered)
	return writeJSON(filepath.Join(s.rootDir, datesFileName), ordered)
}

// LoadMonsters 读取某日期的怪物记录；无文件时返回空数组
func (s *Store) LoadMonsters(date string) ([]types.Monster, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	monsters, err := readJSON[[]types.Monster](s.monsterFilePath(date))
	if err != nil {
		return nil, err
	}
	if monsters == nil {
		return []types.Monster{}, nil
	}
	return *monsters, nil
}

// SaveMonsters 覆写某日期的怪物记录；空数组时删除文件并移出索引（与 React 版语义一致）
func (s *Store) SaveMonsters(date string, monsters []types.Monster) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(monsters) == 0 {
		if err := os.Remove(s.monsterFilePath(date)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("删除日期文件失败: %w", err)
		}
		dates, err := s.readDatesLocked()
		if err != nil {
			return err
		}
		next := make([]string, 0, len(dates))
		for _, item := range dates {
			if item != date {
				next = append(next, item)
			}
		}
		return s.saveDates(next)
	}
	if err := writeJSON(s.monsterFilePath(date), monsters); err != nil {
		return err
	}
	dates, err := s.readDatesLocked()
	if err != nil {
		return err
	}
	return s.saveDates(append(dates, date))
}

// EnsureDate 确保日期存在于索引中（不存在时写入空文件并登记）
func (s *Store) EnsureDate(date string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	dates, err := s.readDatesLocked()
	if err != nil {
		return err
	}
	for _, item := range dates {
		if item == date {
			return nil
		}
	}
	if err := writeJSON(s.monsterFilePath(date), []types.Monster{}); err != nil {
		return err
	}
	return s.saveDates(append(dates, date))
}

// ExportMonsters 导出全部日期索引与每日记录（供数据导出）
func (s *Store) ExportMonsters() ([]string, map[string][]types.Monster, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dates, err := s.readDatesLocked()
	if err != nil {
		return nil, nil, err
	}
	files := make(map[string][]types.Monster, len(dates))
	for _, date := range dates {
		monsters, err := readJSON[[]types.Monster](s.monsterFilePath(date))
		if err != nil {
			return nil, nil, err
		}
		if monsters == nil {
			files[date] = []types.Monster{}
			continue
		}
		files[date] = *monsters
	}
	return dates, files, nil
}

// ReplaceMonsters 全量覆盖怪物数据：清理多余日期文件，写入全部记录并重建索引
func (s *Store) ReplaceMonsters(dates []string, files map[string][]types.Monster) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	keep := make(map[string]struct{}, len(dates))
	for _, date := range dates {
		keep[date] = struct{}{}
	}
	if err := s.removeStaleMonsterFiles(keep); err != nil {
		return err
	}
	for _, date := range dates {
		monsters := files[date]
		if monsters == nil {
			monsters = []types.Monster{}
		}
		if err := writeJSON(s.monsterFilePath(date), monsters); err != nil {
			return err
		}
	}
	return s.saveDates(dates)
}

// removeStaleMonsterFiles 删除不在保留集合内的日期文件
func (s *Store) removeStaleMonsterFiles(keep map[string]struct{}) error {
	entries, err := os.ReadDir(s.rootDir)
	if err != nil {
		return fmt.Errorf("读取存储目录失败: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, monsterFilePrefix) || !strings.HasSuffix(name, jsonFileExt) {
			continue
		}
		date := strings.TrimSuffix(strings.TrimPrefix(name, monsterFilePrefix), jsonFileExt)
		if _, ok := keep[date]; ok {
			continue
		}
		if err := os.Remove(filepath.Join(s.rootDir, name)); err != nil {
			return fmt.Errorf("删除过期日期文件失败: %w", err)
		}
	}
	return nil
}

// readDatesLocked 持锁状态下读取日期索引
func (s *Store) readDatesLocked() ([]string, error) {
	dates, err := readJSON[[]string](filepath.Join(s.rootDir, datesFileName))
	if err != nil {
		return nil, err
	}
	if dates == nil {
		return []string{}, nil
	}
	return *dates, nil
}

// #endregion

// #region 历史与级联默认值

// LoadHistory 读取历史状态；无文件时返回空状态。
// 加载时清洗脏数据：丢弃无 counts 数组的旧版记录，键序与映射互相对齐。
func (s *Store) LoadHistory() (types.HistoryState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, err := readJSON[types.HistoryState](filepath.Join(s.rootDir, historyFileName))
	if err != nil {
		return types.HistoryState{}, err
	}
	if state == nil {
		return types.HistoryState{
			NameMonsterMap: types.NameMonsterMap{},
			NameOrder:      []string{},
			FormDefaults: types.FormDefaults{
				CountByName: map[string]string{},
				NameByType:  map[types.MonsterType]string{},
			},
		}, nil
	}
	// 旧版单数量结构的记录没有 counts 字段（解析后为 nil），过滤丢弃避免脏数据
	for name, record := range state.NameMonsterMap {
		if record.Counts == nil {
			delete(state.NameMonsterMap, name)
		}
	}
	if state.NameMonsterMap == nil {
		state.NameMonsterMap = types.NameMonsterMap{}
	}
	// 键序对齐：移除已不存在的名称，把映射中缺失序位的名称补到末尾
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
	return *state, nil
}

// SaveHistory 覆写历史状态
func (s *Store) SaveHistory(state types.HistoryState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(filepath.Join(s.rootDir, historyFileName), state)
}

// #endregion

// #region 账号记录

// ListAccounts 读取全部账号记录；无文件时返回空数组
func (s *Store) ListAccounts() ([]types.AccountRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	accounts, err := readJSON[[]types.AccountRecord](filepath.Join(s.rootDir, accountsFileName))
	if err != nil {
		return nil, err
	}
	if accounts == nil {
		return []types.AccountRecord{}, nil
	}
	return *accounts, nil
}

// SaveAccounts 覆写全部账号记录
func (s *Store) SaveAccounts(accounts []types.AccountRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(filepath.Join(s.rootDir, accountsFileName), accounts)
}

// LoadSettings 读取应用设置；无文件时返回 nil（由调用方合并默认值）
func (s *Store) LoadSettings() (*types.Settings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return readJSON[types.Settings](filepath.Join(s.rootDir, settingsFileName))
}

// SaveSettings 覆写应用设置
func (s *Store) SaveSettings(settings types.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(filepath.Join(s.rootDir, settingsFileName), settings)
}

// LoadTimerState 读取计时器运行时状态；无文件时返回 nil
func (s *Store) LoadTimerState() (*types.TimerRuntimeState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return readJSON[types.TimerRuntimeState](filepath.Join(s.rootDir, timerStateFileName))
}

// SaveTimerState 覆写计时器运行时状态（主进程计时变更与心跳写入）
func (s *Store) SaveTimerState(state types.TimerRuntimeState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return writeJSON(filepath.Join(s.rootDir, timerStateFileName), state)
}

// #endregion
