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
)

// apiBaseURL Gitee OpenAPI 根地址（提取为包级变量便于单测替换）
var apiBaseURL = "https://gitee.com/api/v5"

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
	req.Header.Set("User-Agent", "monster-wails-updater")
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

// FetchLatestRelease 获取 Gitee 仓库最新 Release（优先 latest 接口，为空或 404 时回退列表接口取首个正式版）
func FetchLatestRelease(ctx context.Context, client *http.Client, owner, repo string) (*release, error) {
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
