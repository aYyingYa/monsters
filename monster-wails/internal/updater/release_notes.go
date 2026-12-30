package updater

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// #region 升级区间更新日志

const (
	releaseHistoryPageSize = 100
	releaseHistoryMaxPages = 20
	incompleteReleaseNotes = "历史更新日志获取不完整，当前仅展示目标版本的更新日志。"
	emptyReleaseNotes      = "此版本未提供更新日志。"
)

func fetchReleaseHistory(ctx context.Context, client *http.Client, owner, repo string) ([]release, error) {
	base := fmt.Sprintf("%s/repos/%s/%s/releases", strings.TrimRight(apiBaseURL, "/"), url.PathEscape(owner), url.PathEscape(repo))
	var history []release
	for page := 1; page <= releaseHistoryMaxPages; page++ {
		endpoint := fmt.Sprintf("%s?direction=desc&per_page=%d&page=%d", base, releaseHistoryPageSize, page)
		var list []release
		status, err := doGetJSON(ctx, client, endpoint, &list)
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("历史更新日志服务器返回异常状态码: %d", status)
		}
		if list == nil {
			return nil, fmt.Errorf("历史更新日志列表为空响应")
		}
		history = append(history, list...)
		if len(list) < releaseHistoryPageSize {
			return history, nil
		}
	}
	return nil, fmt.Errorf("历史更新日志超过分页查询上限")
}

func formatReleaseNotes(item release) string {
	tag := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(item.TagName), "v"), "V")
	body := strings.TrimSpace(item.Body)
	if body == "" {
		body = emptyReleaseNotes
	}
	return fmt.Sprintf("## v%s\n\n%s", tag, body)
}

func combineReleaseNotes(current, target Version, latest release, history []release) string {
	releasesByVersion := map[Version]release{target: latest}
	for _, item := range history {
		version, err := ParseVersion(item.TagName)
		if err != nil || item.Prerelease || version.PreRelease != "" || Compare(version, current) <= 0 || Compare(version, target) > 0 {
			continue
		}
		if _, exists := releasesByVersion[version]; !exists {
			releasesByVersion[version] = item
		}
	}
	versions := make([]Version, 0, len(releasesByVersion))
	for version := range releasesByVersion {
		versions = append(versions, version)
	}
	sort.Slice(versions, func(left, right int) bool {
		return Compare(versions[left], versions[right]) > 0
	})
	sections := make([]string, 0, len(versions))
	for _, version := range versions {
		sections = append(sections, formatReleaseNotes(releasesByVersion[version]))
	}
	return strings.Join(sections, "\n\n")
}

func fetchUpgradeNotes(ctx context.Context, client *http.Client, owner, repo, currentVersion string, latest release) string {
	if latest.fromWeb {
		// 网页兜底结果已自带直链说明：不再请求历史列表 API（避免 API 限流时额外等待一次注定 403 的请求）
		return formatReleaseNotes(latest)
	}
	fallback := incompleteReleaseNotes + "\n\n" + formatReleaseNotes(latest)
	current, err := ParseVersion(currentVersion)
	if err != nil {
		return fallback
	}
	target, err := ParseVersion(latest.TagName)
	if err != nil {
		return fallback
	}
	historyCtx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()
	history, err := fetchReleaseHistory(historyCtx, client, owner, repo)
	if err != nil {
		return fallback
	}
	return combineReleaseNotes(current, target, latest, history)
}

// #endregion
