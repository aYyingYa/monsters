package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// #region Gitee Releases 查询

const (
	// DefaultOwner 默认 Gitee 仓库所属空间
	DefaultOwner = "zeng-linrong"
	// DefaultRepo 默认 Gitee 仓库路径
	DefaultRepo = "monsters"
	// ChecksumsAssetName 更新包 SHA256 校验文件名
	ChecksumsAssetName = "checksums.txt"
	// httpTimeout 更新接口请求超时时间
	httpTimeout = 8 * time.Second
	// downloadTimeout 更新包下载总超时时间（覆盖响应体读取全程，避免慢速网络中断）
	downloadTimeout = 5 * time.Minute
	// maxResponseBytes 接口响应最大读取字节数（1MB）
	maxResponseBytes = 1 << 20
	// defaultAPIBaseURL Gitee OpenAPI 默认根地址（用于识别测试是否替换了默认 API 地址）
	defaultAPIBaseURL = "https://gitee.com/api/v5"
	// defaultWebPageBaseURL Gitee 网页默认根地址（网页兜底 302 取 tag 与直链下载使用）
	defaultWebPageBaseURL = "https://gitee.com"
	// updateUserAgent 更新器 HTTP 请求 User-Agent（与现有更新器标识一致）
	updateUserAgent = "monster-wails-updater"
	// maxWebRedirects 网页兜底允许的最大重定向跳数
	maxWebRedirects = 5
	// releaseTagPathMarker Release 详情页路径标记（用于从最终跳转 URL 提取 tag）
	releaseTagPathMarker = "/releases/tag/"
	// releaseDownloadPathPart Release 附件直链路径片段（公开直链不走 OpenAPI 限额）
	releaseDownloadPathPart = "/releases/download/"
	// giteeOfficialDomain Gitee 官方主域名（网页跳转白名单仅放行该域及其子域 HTTPS）
	giteeOfficialDomain = "gitee.com"
)

var (
	// apiBaseURL Gitee OpenAPI 根地址（提取为包级变量便于单测替换）
	apiBaseURL = defaultAPIBaseURL
	// webPageBaseURL Gitee 网页根地址（网页兜底使用；单测可显式替换为本地 httptest 地址）
	webPageBaseURL = defaultWebPageBaseURL
)

// Asset Gitee Release 附件
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// release Gitee Release 响应结构
type release struct {
	TagName    string  `json:"tag_name"`
	Name       string  `json:"name"`
	Body       string  `json:"body"`
	Prerelease bool    `json:"prerelease"`
	CreatedAt  string  `json:"created_at"`
	Assets     []Asset `json:"assets"`
	// fromWeb 标记本条结果来自网页兜底通道（不参与 API JSON 解析，用于跳过注定 403 的历史日志 API 分页）
	fromWeb bool `json:"-"`
}

// UpdateInfo 更新检查结果（与前端 UpdateInfo 对应）
type UpdateInfo struct {
	HasUpdate      bool   `json:"hasUpdate"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseName    string `json:"releaseName"`
	ReleaseNotes   string `json:"releaseNotes"`
	PublishedAt    string `json:"publishedAt"`
	AssetName      string `json:"assetName"`
	DownloadURL    string `json:"downloadUrl"`
	ChecksumsURL   string `json:"checksumsUrl"`
	ReleasePageURL string `json:"releasePageUrl"`
	CanAutoApply   bool   `json:"canAutoApply"`
}

// NewHTTPClient 创建更新检查 HTTP 客户端（短超时，快速失败）
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: httpTimeout}
}

// NewDownloadHTTPClient 创建更新包下载 HTTP 客户端（长超时，避免慢速网络下载大文件被中断）
func NewDownloadHTTPClient() *http.Client {
	return &http.Client{Timeout: downloadTimeout}
}

// AssetNameForPlatform 返回指定平台对应的 Release 更新包文件名
func AssetNameForPlatform(goos, goarch string) string {
	switch {
	case goos == "windows" && goarch == "amd64":
		return "monster-wails-windows-amd64.zip"
	case goos == "darwin" && goarch == "arm64":
		return "monster-wails-macos-arm64.zip"
	case goos == "darwin" && goarch == "amd64":
		return "monster-wails-macos-amd64.zip"
	default:
		return ""
	}
}

// doGetJSON 发起带 UA 的 GET 请求并将响应体解析为 JSON
func doGetJSON(ctx context.Context, client *http.Client, endpoint string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("构造更新请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", updateUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("连接更新服务器失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out); err != nil {
		return resp.StatusCode, fmt.Errorf("解析更新信息失败: %w", err)
	}
	return resp.StatusCode, nil
}

// FetchLatestRelease 获取 Gitee 仓库最新 Release（优先 OpenAPI；API 403 限流或网络/解析异常时自动回退网页 302 通道）
// 离线单测只替换 apiBaseURL 而未显式替换 webPageBaseURL 时不访问真实外网网页兜底，保持存量测试封闭。
func FetchLatestRelease(ctx context.Context, client *http.Client, owner, repo string) (*release, error) {
	rel, apiErr := fetchLatestReleaseAPI(ctx, client, owner, repo)
	if apiErr == nil {
		return rel, nil
	}
	if apiBaseURL != defaultAPIBaseURL && webPageBaseURL == defaultWebPageBaseURL {
		return nil, apiErr
	}

	tag, parsedTag, webErr := fetchLatestTagFromWeb(ctx, client, owner, repo)
	if webErr != nil {
		pageBase := strings.TrimRight(webPageBaseURL, "/")
		return nil, fmt.Errorf(
			"检查更新失败：API 通道异常（%v），网页兜底也未成功（%v）。请稍后重试，或在浏览器打开 Release 页手动下载：%s/%s/%s/releases",
			apiErr, webErr, pageBase, url.PathEscape(owner), url.PathEscape(repo),
		)
	}
	return buildWebFallbackRelease(owner, repo, tag, parsedTag), nil
}

// fetchLatestReleaseAPI 纯 OpenAPI 通道获取最新 Release（优先 latest 接口，为空或 404 时回退列表接口取首个正式版）
func fetchLatestReleaseAPI(ctx context.Context, client *http.Client, owner, repo string) (*release, error) {
	base := fmt.Sprintf("%s/repos/%s/%s", strings.TrimRight(apiBaseURL, "/"), url.PathEscape(owner), url.PathEscape(repo))
	var rel release
	status, err := doGetJSON(ctx, client, base+"/releases/latest", &rel)
	if err != nil {
		return nil, err
	}
	if status == http.StatusOK && strings.TrimSpace(rel.TagName) != "" {
		return &rel, nil
	}
	if status != http.StatusOK && status != http.StatusNotFound {
		return nil, fmt.Errorf("更新服务器返回异常状态码: %d", status)
	}

	var list []release
	status, err = doGetJSON(ctx, client, base+"/releases?direction=desc&per_page=5&page=1", &list)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("更新服务器返回异常状态码: %d", status)
	}
	for index := range list {
		item := &list[index]
		if !item.Prerelease && strings.TrimSpace(item.TagName) != "" {
			return item, nil
		}
	}
	return nil, fmt.Errorf("远端仓库尚未发布任何正式版本")
}

// isTrustedWebRedirectURL 校验网页兜底重定向目标是否可信：官方 Gitee 域及其子域的 HTTPS，或本地单测回环地址
func isTrustedWebRedirectURL(target *url.URL) bool {
	if target == nil {
		return false
	}
	scheme := strings.ToLower(target.Scheme)
	host := strings.ToLower(target.Hostname())
	if scheme == "https" && (host == giteeOfficialDomain || strings.HasSuffix(host, "."+giteeOfficialDomain)) {
		return true
	}
	// 仅允许本地回环地址供 httptest 单测走真实 302 跳转，任何外网 HTTP 或第三方域名一律拒绝
	if host == "127.0.0.1" || host == "localhost" {
		return scheme == "http" || scheme == "https"
	}
	return false
}

// fetchLatestTagFromWeb 通过网页 /releases/latest 的 302 跳转获取最新 tag（不占 Gitee OpenAPI 限额）。
// 跟随白名单重定向拿到最终 URL 后立即关闭响应流（不下载网页正文），并做 SemVer 合法性校验。
func fetchLatestTagFromWeb(ctx context.Context, client *http.Client, owner, repo string) (string, Version, error) {
	pageBase := strings.TrimRight(webPageBaseURL, "/")
	latestURL := fmt.Sprintf("%s/%s/%s/releases/latest", pageBase, url.PathEscape(owner), url.PathEscape(repo))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return "", Version{}, fmt.Errorf("构造网页兜底请求失败: %w", err)
	}
	req.Header.Set("User-Agent", updateUserAgent)
	req.Header.Set("Accept", "text/html")

	// 复制一份客户端仅覆盖本次请求的 CheckRedirect，避免修改调用方共享 client 影响后续下载跳转
	webClient := *client
	webClient.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > maxWebRedirects {
			return fmt.Errorf("网页兜底重定向次数超过上限 %d", maxWebRedirects)
		}
		if !isTrustedWebRedirectURL(next.URL) {
			return fmt.Errorf("更新网页重定向地址不可信已拦截: %s", next.URL.Redacted())
		}
		return nil
	}

	resp, err := webClient.Do(req)
	if err != nil {
		return "", Version{}, fmt.Errorf("网页兜底连接或跳转失败: %w", err)
	}
	if resp == nil {
		return "", Version{}, fmt.Errorf("网页兜底响应为空")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", Version{}, fmt.Errorf("网页兜底查询最新版本失败（HTTP %d）", resp.StatusCode)
	}
	if resp.Request == nil || resp.Request.URL == nil {
		return "", Version{}, fmt.Errorf("网页兜底未返回最终跳转地址")
	}

	finalPath := resp.Request.URL.Path
	markerIndex := strings.LastIndex(finalPath, releaseTagPathMarker)
	if markerIndex < 0 {
		return "", Version{}, fmt.Errorf("网页兜底未返回有效的 Release tag 跳转地址")
	}
	tagRest := finalPath[markerIndex+len(releaseTagPathMarker):]
	if slashIndex := strings.IndexByte(tagRest, '/'); slashIndex >= 0 {
		tagRest = tagRest[:slashIndex]
	}
	tag, unescapeErr := url.PathUnescape(tagRest)
	tag = strings.TrimSpace(tag)
	if unescapeErr != nil || tag == "" {
		return "", Version{}, fmt.Errorf("网页兜底 tag 解码失败")
	}
	parsed, parseErr := ParseVersion(tag)
	if parseErr != nil {
		return "", Version{}, fmt.Errorf("网页兜底返回的版本号非法: %q", tag)
	}
	return tag, parsed, nil
}

// buildWebFallbackRelease 用网页通道拿到的合法 tag 构造带固定直链资产的 Release（预发布属性按 tag 判定）
func buildWebFallbackRelease(owner, repo, tag string, parsed Version) *release {
	pageBase := strings.TrimRight(webPageBaseURL, "/")
	escOwner, escRepo, escTag := url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(tag)
	assetURL := func(name string) string {
		return fmt.Sprintf("%s/%s/%s%s%s/%s", pageBase, escOwner, escRepo, releaseDownloadPathPart, escTag, url.PathEscape(name))
	}
	winAsset := AssetNameForPlatform("windows", "amd64")
	macAsset := AssetNameForPlatform("darwin", "arm64")
	pageURL := fmt.Sprintf("%s/%s/%s%s%s", pageBase, escOwner, escRepo, releaseTagPathMarker, escTag)

	return &release{
		TagName: tag,
		Name:    "Monster " + tag,
		Body: fmt.Sprintf(
			"发现新版本 %s。\n\n说明：当前 Gitee API 触发了匿名访问限流或临时异常，已自动切换网页通道获取版本与下载地址，不影响直接下载与自动更新。\n完整更新日志可在 Release 页面查看：%s",
			tag, pageURL,
		),
		Prerelease: parsed.PreRelease != "",
		Assets: []Asset{
			{Name: winAsset, BrowserDownloadURL: assetURL(winAsset)},
			{Name: macAsset, BrowserDownloadURL: assetURL(macAsset)},
			{Name: ChecksumsAssetName, BrowserDownloadURL: assetURL(ChecksumsAssetName)},
		},
		fromWeb: true,
	}
}

// Check 检查指定平台是否有新版本，并匹配对应更新包与校验文件下载地址
func Check(ctx context.Context, client *http.Client, owner, repo, currentVersion, goos, goarch string) (UpdateInfo, error) {
	info := UpdateInfo{CurrentVersion: currentVersion}
	rel, err := FetchLatestRelease(ctx, client, owner, repo)
	if err != nil {
		return info, err
	}
	latestTag := strings.TrimSpace(rel.TagName)
	info.LatestVersion = latestTag
	info.ReleaseName = strings.TrimSpace(rel.Name)
	info.ReleaseNotes = strings.TrimSpace(rel.Body)
	info.PublishedAt = strings.TrimSpace(rel.CreatedAt)
	info.ReleasePageURL = fmt.Sprintf("https://gitee.com/%s/%s/releases/tag/%s", owner, repo, url.PathEscape(latestTag))
	info.HasUpdate = !rel.Prerelease && IsNewer(latestTag, currentVersion)
	if !info.HasUpdate {
		return info, nil
	}
	info.ReleaseNotes = fetchUpgradeNotes(ctx, client, owner, repo, currentVersion, *rel)
	assetName := AssetNameForPlatform(goos, goarch)
	for _, asset := range rel.Assets {
		switch asset.Name {
		case assetName:
			info.AssetName = asset.Name
			info.DownloadURL = asset.BrowserDownloadURL
		case ChecksumsAssetName:
			info.ChecksumsURL = asset.BrowserDownloadURL
		}
	}
	return info, nil
}

// #endregion
