package domain

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"monster-wails/internal/types"
)

// #region 校验正则与错误

var (
	// uidPattern uid 校验（9 位数字）
	uidPattern = regexp.MustCompile(`^\d{9}$`)
	// accountPattern 账号校验（手机号或邮箱）
	accountPattern = regexp.MustCompile(`^(?:1\d{10}|[^\s@]+@[^\s@]+\.[^\s@]+)$`)
	// countPattern 数量校验（非负整数，与前端输入归一化后的有效格式一致）
	countPattern = regexp.MustCompile(`^\d+$`)
)

var (
	// ErrUIDRequired uid 为空
	ErrUIDRequired = errors.New("请输入uid")
	// ErrUIDInvalid uid 格式非法
	ErrUIDInvalid = errors.New("uid 为9位数字")
	// ErrAccountNameRequired 账号名为空
	ErrAccountNameRequired = errors.New("请输入账号名")
	// ErrAccountRequired 账号为空
	ErrAccountRequired = errors.New("请输入手机号或邮箱")
	// ErrAccountInvalid 账号格式非法
	ErrAccountInvalid = errors.New("请输入正确的手机号或邮箱")
	// ErrPasswordRequired 密码为空
	ErrPasswordRequired = errors.New("请输入密码")
	// ErrNameRequired 怪物名称为空
	ErrNameRequired = errors.New("请输入怪物名称")
	// ErrTypeRequired 怪物类型为空
	ErrTypeRequired = errors.New("请选择怪物类型")
	// ErrCountRequired 怪物数量为空
	ErrCountRequired = errors.New("请输入怪物数量")
	// ErrCountInvalid 怪物数量非法
	ErrCountInvalid = errors.New("请输入有效的数字")
	// ErrWeekdaysRequired 高亮星期为空
	ErrWeekdaysRequired = errors.New("请选择高亮星期")
	// ErrDuplicateUID uid 重复
	ErrDuplicateUID = errors.New("uid 已存在，请更换")
)

// #endregion

// #region 校验实现

// ValidateMonsterForm 校验怪物表单并返回解析后的数量
func ValidateMonsterForm(values types.MonsterFormValues) (int, error) {
	if strings.TrimSpace(values.Name) == "" {
		return 0, ErrNameRequired
	}
	if values.Type == "" {
		return 0, ErrTypeRequired
	}
	if values.Count == "" {
		return 0, ErrCountRequired
	}
	if !countPattern.MatchString(values.Count) {
		return 0, ErrCountInvalid
	}
	count, err := strconv.Atoi(values.Count)
	if err != nil {
		return 0, ErrCountInvalid
	}
	return count, nil
}

// ValidateAccountForm 校验账号表单（uid / 账号名 / 账号 / 密码 / 高亮规则联动）
func ValidateAccountForm(values types.AccountFormValues) error {
	if values.UID == "" {
		return ErrUIDRequired
	}
	if !uidPattern.MatchString(values.UID) {
		return ErrUIDInvalid
	}
	if strings.TrimSpace(values.AccountName) == "" {
		return ErrAccountNameRequired
	}
	if values.Account == "" {
		return ErrAccountRequired
	}
	if !accountPattern.MatchString(values.Account) {
		return ErrAccountInvalid
	}
	if values.Password == "" {
		return ErrPasswordRequired
	}
	if values.HighlightRule == types.HighlightRuleWeekday && len(values.HighlightWeekdays) == 0 {
		return ErrWeekdaysRequired
	}
	return nil
}

// #endregion
