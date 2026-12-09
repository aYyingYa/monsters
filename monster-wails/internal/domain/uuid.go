package domain

import (
	"crypto/rand"
	"fmt"
)

// #region UUID 生成

// uuidVersion 随机 UUID 版本号（v4）
const uuidVersion = 4

// uuidVariant 随机 UUID 变体位掩码与取值
const (
	uuidVariantMask  = 0x3f
	uuidVariantValue = 0x80
	uuidByteLength   = 16
)

// NewUUID 生成 RFC 4122 v4 随机 UUID（零依赖，替代 github.com/google/uuid）
func NewUUID() (string, error) {
	var data [uuidByteLength]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", fmt.Errorf("生成随机数失败: %w", err)
	}
	// 设置版本号与变体位
	data[6] = (data[6] & 0x0f) | (uuidVersion << 4)
	data[8] = (data[8] & uuidVariantMask) | uuidVariantValue
	return fmt.Sprintf("%x-%x-%x-%x-%x", data[0:4], data[4:6], data[6:8], data[8:10], data[10:16]), nil
}

// MustUUID 生成 UUID，失败时 panic（随机源不可用在桌面端视为致命错误）
func MustUUID() string {
	id, err := NewUUID()
	if err != nil {
		panic(err)
	}
	return id
}

// #endregion
