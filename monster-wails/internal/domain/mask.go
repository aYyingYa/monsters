package domain

import (
	"regexp"
	"strings"
)

// #region 脱敏常量与正则

const (
	// phoneLength 中国大陆手机号长度
	phoneLength = 11
	// phonePrefixLength 手机号保留前缀长度
	phonePrefixLength = 3
	// phoneSuffixLength 手机号保留后缀长度
	phoneSuffixLength = 4
	// emailPrefixLength 邮箱用户名保留长度
	emailPrefixLength = 3
	// shortMaskKeepLength 过短文本保留长度
	shortMaskKeepLength = 1
	// commonPrefixLength 通用脱敏保留前缀长度
	commonPrefixLength = 2
	// commonSuffixLength 通用脱敏保留后缀长度
	commonSuffixLength = 2
	// maskPlaceholder 统一脱敏占位符
	maskPlaceholder = "****"
)

var (
	// phonePattern 手机号正则
	phonePattern = regexp.MustCompile(`^1\d+$`)
	// emailPattern 邮箱正则
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)
)

// #endregion

// #region 脱敏实现

// maskPhone 对手机号脱敏：保留前 3 位与后 4 位
func maskPhone(phone string) string {
	return phone[:phonePrefixLength] + maskPlaceholder + phone[len(phone)-phoneSuffixLength:]
}

// maskEmail 对邮箱脱敏：用户名仅保留前 3 个字符
func maskEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	userName := parts[0]
	domain := ""
	if len(parts) == 2 {
		domain = parts[1]
	}
	runes := []rune(userName)
	if len(runes) > emailPrefixLength {
		runes = runes[:emailPrefixLength]
	}
	return string(runes) + maskPlaceholder + "@" + domain
}

// maskCommon 通用脱敏：保留前 2 位与后 2 位，过短时仅保留前 1 位
func maskCommon(text string) string {
	runes := []rune(text)
	if len(runes) >= commonPrefixLength+commonSuffixLength {
		return string(runes[:commonPrefixLength]) + maskPlaceholder + string(runes[len(runes)-commonSuffixLength:])
	}
	return string(runes[:shortMaskKeepLength]) + maskPlaceholder
}

// MaskAccount 对账号（手机号或邮箱）脱敏，展示用
func MaskAccount(account string) string {
	if emailPattern.MatchString(account) {
		return maskEmail(account)
	}
	if len(account) == phoneLength && phonePattern.MatchString(account) {
		return maskPhone(account)
	}
	return maskCommon(account)
}

// #endregion
