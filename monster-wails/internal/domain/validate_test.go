package domain

import (
	"errors"
	"testing"

	"monster-wails/internal/types"
)

// #region 怪物表单校验测试

func TestValidateMonsterForm(t *testing.T) {
	valid := types.MonsterFormValues{
		Name:             "月铁",
		Count:            "30",
		Type:             types.MonsterTypeElite,
		IsInCurrentWorld: true,
	}
	count, err := ValidateMonsterForm(valid)
	if err != nil || count != 30 {
		t.Errorf("合法表单校验 = (%d, %v)，期望 (30, nil)", count, err)
	}
	cases := []struct {
		// name 用例名
		name string
		// mutate 表单修改
		mutate func(*types.MonsterFormValues)
		// wantErr 期望错误
		wantErr error
	}{
		{name: "名称为空", mutate: func(v *types.MonsterFormValues) { v.Name = " " }, wantErr: ErrNameRequired},
		{name: "类型为空", mutate: func(v *types.MonsterFormValues) { v.Type = "" }, wantErr: ErrTypeRequired},
		{name: "数量为空", mutate: func(v *types.MonsterFormValues) { v.Count = "" }, wantErr: ErrCountRequired},
		{name: "数量含字母", mutate: func(v *types.MonsterFormValues) { v.Count = "12a" }, wantErr: ErrCountInvalid},
		{name: "数量为负数", mutate: func(v *types.MonsterFormValues) { v.Count = "-5" }, wantErr: ErrCountInvalid},
		{name: "数量为小数", mutate: func(v *types.MonsterFormValues) { v.Count = "1.5" }, wantErr: ErrCountInvalid},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			values := valid
			item.mutate(&values)
			if _, err := ValidateMonsterForm(values); !errors.Is(err, item.wantErr) {
				t.Errorf("ValidateMonsterForm() err = %v，期望 %v", err, item.wantErr)
			}
		})
	}
}

// #endregion

// #region 账号表单校验测试

// validAccountForm 合法账号表单
func validAccountForm() types.AccountFormValues {
	return types.AccountFormValues{
		UID:         "123456789",
		AccountName: "测试账号",
		Account:     "13812345678",
		Password:    "secret",
	}
}

func TestValidateAccountForm(t *testing.T) {
	if err := ValidateAccountForm(validAccountForm()); err != nil {
		t.Errorf("合法表单校验失败: %v", err)
	}
	// 邮箱账号合法
	emailForm := validAccountForm()
	emailForm.Account = "monster@example.com"
	if err := ValidateAccountForm(emailForm); err != nil {
		t.Errorf("邮箱账号校验失败: %v", err)
	}
	cases := []struct {
		// name 用例名
		name string
		// mutate 表单修改
		mutate func(*types.AccountFormValues)
		// wantErr 期望错误
		wantErr error
	}{
		{name: "uid为空", mutate: func(v *types.AccountFormValues) { v.UID = "" }, wantErr: ErrUIDRequired},
		{name: "uid非9位", mutate: func(v *types.AccountFormValues) { v.UID = "12345" }, wantErr: ErrUIDInvalid},
		{name: "uid含字母", mutate: func(v *types.AccountFormValues) { v.UID = "12345678a" }, wantErr: ErrUIDInvalid},
		{name: "账号名为空", mutate: func(v *types.AccountFormValues) { v.AccountName = " " }, wantErr: ErrAccountNameRequired},
		{name: "账号为空", mutate: func(v *types.AccountFormValues) { v.Account = "" }, wantErr: ErrAccountRequired},
		{name: "账号格式非法", mutate: func(v *types.AccountFormValues) { v.Account = "abc" }, wantErr: ErrAccountInvalid},
		{name: "密码为空", mutate: func(v *types.AccountFormValues) { v.Password = "" }, wantErr: ErrPasswordRequired},
		{
			name: "每周规则未选星期",
			mutate: func(v *types.AccountFormValues) {
				v.HighlightRule = types.HighlightRuleWeekday
				v.HighlightWeekdays = nil
			},
			wantErr: ErrWeekdaysRequired,
		},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			values := validAccountForm()
			item.mutate(&values)
			if err := ValidateAccountForm(values); !errors.Is(err, item.wantErr) {
				t.Errorf("ValidateAccountForm() err = %v，期望 %v", err, item.wantErr)
			}
		})
	}
	// 每周规则选了星期则合法
	weekdayForm := validAccountForm()
	weekdayForm.HighlightRule = types.HighlightRuleWeekday
	weekdayForm.HighlightWeekdays = []int{1, 3}
	if err := ValidateAccountForm(weekdayForm); err != nil {
		t.Errorf("已选星期的每周规则校验失败: %v", err)
	}
}

// #endregion
