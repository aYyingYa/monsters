package updater

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// #region Gitee Release 查询测试

func withAPIBase(t *testing.T, base string) {
	t.Helper()
	original := apiBaseURL
	apiBaseURL = base
	t.Cleanup(func() { apiBaseURL = original })
}

func TestAssetNameForPlatform(t *testing.T) {
	if got := AssetNameForPlatform("windows", "amd64"); got != "monster-wails-windows-amd64.zip" {
		t.Errorf("windows/amd64 资产名 = %q", got)
	}
	if got := AssetNameForPlatform("darwin", "arm64"); got != "monster-wails-macos-arm64.zip" {
		t.Errorf("darwin/arm64 资产名 = %q", got)
	}
	if got := AssetNameForPlatform("linux", "amd64"); got != "" {
		t.Errorf("不支持的平台应返回空串，得到 %q", got)
	}
}

func TestCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/"+DefaultOwner+"/"+DefaultRepo+"/releases/latest" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{
			"tag_name": "v1.3.0",
			"name": "v1.3.0 更新",
			"body": "- 新增自动更新",
			"prerelease": false,
			"created_at": "2026-12-11T12:00:00+08:00",
			"assets": [
				{"name": "monster-wails-windows-amd64.zip", "browser_download_url": "https://example.com/win.zip"},
				{"name": "monster-wails-macos-arm64.zip", "browser_download_url": "https://example.com/mac.zip"},
				{"name": "checksums.txt", "browser_download_url": "https://example.com/checksums.txt"},
				{"name": "v1.3.0.zip", "browser_download_url": "https://example.com/src.zip"}
			]
		}`)
	}))
	defer server.Close()
	withAPIBase(t, server.URL)

	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.2.6", "darwin", "arm64")
	if err != nil {
		t.Fatalf("Check 失败: %v", err)
	}
	if !info.HasUpdate || info.LatestVersion != "v1.3.0" {
		t.Errorf("应检测到新版本 v1.3.0，得到 %+v", info)
	}
	if info.DownloadURL != "https://example.com/mac.zip" || info.AssetName != "monster-wails-macos-arm64.zip" {
		t.Errorf("应匹配 macOS 更新包而非源码包，得到 %+v", info)
	}
	if info.ChecksumsURL != "https://example.com/checksums.txt" {
		t.Errorf("应匹配 checksums.txt，得到 %q", info.ChecksumsURL)
	}

	upToDate, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.3.0", "darwin", "arm64")
	if err != nil {
		t.Fatalf("Check 已最新失败: %v", err)
	}
	if upToDate.HasUpdate {
		t.Error("当前版本已是最新时不应提示更新")
	}
}

func TestFetchLatestReleaseEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	withAPIBase(t, server.URL)

	if _, err := FetchLatestRelease(context.Background(), server.Client(), DefaultOwner, DefaultRepo); err == nil {
		t.Error("latest 与列表均为 404 时应返回尚未发布版本的错误")
	}
}

func TestFetchLatestReleaseFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/repos/"+DefaultOwner+"/"+DefaultRepo+"/releases/latest" {
			_, _ = fmt.Fprint(w, `null`)
			return
		}
		_, _ = fmt.Fprint(w, `[
			{"tag_name":"v1.3.1-beta.1","prerelease":true},
			{"tag_name":"v1.3.0","prerelease":false,"body":"正式版"}
		]`)
	}))
	defer server.Close()
	withAPIBase(t, server.URL)

	rel, err := FetchLatestRelease(context.Background(), server.Client(), DefaultOwner, DefaultRepo)
	if err != nil {
		t.Fatalf("回退查询失败: %v", err)
	}
	if rel.TagName != "v1.3.0" {
		t.Errorf("应跳过预发布版选中 v1.3.0，得到 %q", rel.TagName)
	}
}

// #endregion
