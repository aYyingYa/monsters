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

// NewHTTPClient 创建带超时的更新检查 HTTP 客户端
func NewHTTPClient() *http.Client {
	return &http.Client{Timeout: httpTimeout}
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

// FetchLatestRelease 获取 Gitee 仓库最新 Release（公开仓库无需 Token）
func FetchLatestRelease(ctx context.Context, client *http.Client, owner, repo string) (*release, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases/latest", strings.TrimRight(apiBaseURL, "/"), url.PathEscape(owner), url.PathEscape(repo))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("构造更新请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "monster-wails-updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接更新服务器失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("远端仓库尚未发布任何版本")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("更新服务器返回异常状态码: %d", resp.StatusCode)
	}
	var rel release
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&rel); err != nil {
		return nil, fmt.Errorf("解析更新信息失败: %w", err)
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return nil, fmt.Errorf("更新信息缺少版本标签")
	}
	return &rel, nil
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
