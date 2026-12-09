package domain

import "testing"

// #region 脱敏测试用例（与 src/utils/mask.test.ts 对齐）

func TestMaskAccount(t *testing.T) {
	cases := []struct {
		// name 用例名
		name string
		// input 原始账号
		input string
		// want 期望脱敏结果
		want string
	}{
		{name: "手机号保留前3后4", input: "13812345678", want: "138****5678"},
		{name: "邮箱用户名保留前3位", input: "monster@example.com", want: "mon****@example.com"},
		{name: "通用长文本保留前2后2", input: "abcdefghij", want: "ab****ij"},
		{name: "过短文本仅保留前1位", input: "ab", want: "a****"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			if got := MaskAccount(item.input); got != item.want {
				t.Errorf("MaskAccount(%q) = %q，期望 %q", item.input, got, item.want)
			}
		})
	}
}

// #endregion
