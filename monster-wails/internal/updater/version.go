package updater

import (
	"fmt"
	"strconv"
	"strings"
)

// #region 语义化版本解析与比较

// Version 语义化版本（核心版本 + 可选预发布标识）
type Version struct {
	Major      int
	Minor      int
	Patch      int
	PreRelease string
}

// ParseVersion 解析 v1.2.3 / 1.2.3 / 1.2.3-beta.1 格式的版本号
func ParseVersion(raw string) (Version, error) {
	trimmed := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw), "v"), "V")
	if trimmed == "" {
		return Version{}, fmt.Errorf("版本号为空")
	}
	coreAndPre := strings.SplitN(trimmed, "+", 2)
	coreAndPreParts := strings.SplitN(coreAndPre[0], "-", 2)
	nums := strings.Split(coreAndPreParts[0], ".")
	if len(nums) == 0 || len(nums) > 3 {
		return Version{}, fmt.Errorf("版本号格式非法: %s", raw)
	}
	parsed := make([]int, 3)
	for index, part := range nums {
		if part == "" {
			return Version{}, fmt.Errorf("版本号段为空: %s", raw)
		}
		num, err := strconv.Atoi(part)
		if err != nil || num < 0 {
			return Version{}, fmt.Errorf("版本号段非负整数校验失败: %s", raw)
		}
		parsed[index] = num
	}
	version := Version{Major: parsed[0], Minor: parsed[1], Patch: parsed[2]}
	if len(coreAndPreParts) == 2 {
		version.PreRelease = coreAndPreParts[1]
	}
	return version, nil
}

// Compare 比较两个版本：a > b 返回 1，a == b 返回 0，a < b 返回 -1（正式版高于同号预发布版）
func Compare(a, b Version) int {
	for _, pair := range [][2]int{{a.Major, b.Major}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if pair[0] != pair[1] {
			if pair[0] > pair[1] {
				return 1
			}
			return -1
		}
	}
	if a.PreRelease == b.PreRelease {
		return 0
	}
	if a.PreRelease == "" {
		return 1
	}
	if b.PreRelease == "" {
		return -1
	}
	return strings.Compare(a.PreRelease, b.PreRelease)
}

// IsNewer 判断 latest 是否严格高于 current（任一版本号非法时返回 false）
func IsNewer(latest, current string) bool {
	latestVersion, err := ParseVersion(latest)
	if err != nil {
		return false
	}
	currentVersion, err := ParseVersion(current)
	if err != nil {
		return false
	}
	return Compare(latestVersion, currentVersion) > 0
}

// #endregion
