package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// #region 网页兜底测试辅助

// withWebPageBase 替换网页兜底根地址并在测试结束恢复默认值
func withWebPageBase(t *testing.T, base string) {
	t.Helper()
	original := webPageBaseURL
	webPageBaseURL = base
	t.Cleanup(func() { webPageBaseURL = original })
}

// #endregion

// #region API 403 与网络异常回退网页 302 测试

func TestWebFallbackOnAPI403(t *testing.T) {
	var apiLatestHits, apiListHits, webHits int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v5/repos/" + DefaultOwner + "/" + DefaultRepo + "/releases/latest":
			atomic.AddInt32(&apiLatestHits, 1)
			w.WriteHeader(http.StatusForbidden)
			_, _ = fmt.Fprint(w, `{"message":"403 Forbidden: rate limit exceeded"}`)
		case "/api/v5/repos/" + DefaultOwner + "/" + DefaultRepo + "/releases":
			atomic.AddInt32(&apiListHits, 1)
			w.WriteHeader(http.StatusForbidden)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/latest":
			atomic.AddInt32(&webHits, 1)
			w.Header().Set("Location", server.URL+"/"+DefaultOwner+"/"+DefaultRepo+"/releases/tag/v1.8.8")
			w.WriteHeader(http.StatusFound)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/tag/v1.8.8":
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprint(w, "<html><body>release v1.8.8</body></html>")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withAPIBase(t, server.URL+"/api/v5")
	withWebPageBase(t, server.URL)

	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.8.7", "windows", "amd64")
	if err != nil {
		t.Fatalf("API 403 时网页兜底应成功，实得错误: %v", err)
	}
	if !info.HasUpdate || info.LatestVersion != "v1.8.8" {
		t.Fatalf("应检测到 v1.8.8 新版本: %+v", info)
	}
	wantZip := server.URL + "/" + DefaultOwner + "/" + DefaultRepo + "/releases/download/v1.8.8/monster-wails-windows-amd64.zip"
	wantSums := server.URL + "/" + DefaultOwner + "/" + DefaultRepo + "/releases/download/v1.8.8/" + ChecksumsAssetName
	if info.DownloadURL != wantZip || info.ChecksumsURL != wantSums || info.AssetName != "monster-wails-windows-amd64.zip" {
		t.Errorf("直链下载地址不符合预期: %+v", info)
	}
	if info.ReleaseNotes == "" || info.AssetName == "" {
		t.Errorf("更新说明与资产名不应为空: %+v", info)
	}
	if got := atomic.LoadInt32(&apiListHits); got != 0 {
		t.Errorf("网页兜底不应再请求历史列表 API，实得请求 %d 次", got)
	}
	if got := atomic.LoadInt32(&apiLatestHits); got != 1 {
		t.Errorf("latest API 应只请求 1 次即转兜底，实得 %d 次", got)
	}
	if got := atomic.LoadInt32(&webHits); got != 1 {
		t.Errorf("网页 /releases/latest 应请求 1 次，实得 %d 次", got)
	}

	upToDate, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.8.8", "windows", "amd64")
	if err != nil || upToDate.HasUpdate {
		t.Errorf("当前版本已是网页兜底 tag 时不应报更新或报错: %+v, err=%v", upToDate, err)
	}
}

func TestWebFallbackDownloadAndVerifyEndToEnd(t *testing.T) {
	packageBytes := []byte("fake release zip payload for web fallback")
	digest := sha256.Sum256(packageBytes)
	sumsBody := hex.EncodeToString(digest[:]) + "  monster-wails-windows-amd64.zip\n"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v5/repos/" + DefaultOwner + "/" + DefaultRepo + "/releases/latest":
			w.WriteHeader(http.StatusForbidden)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/latest":
			w.Header().Set("Location", "http://"+r.Host+"/"+DefaultOwner+"/"+DefaultRepo+"/releases/tag/v1.8.8")
			w.WriteHeader(http.StatusFound)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/tag/v1.8.8":
			w.WriteHeader(http.StatusOK)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/download/v1.8.8/monster-wails-windows-amd64.zip":
			_, _ = w.Write(packageBytes)
		case "/" + DefaultOwner + "/" + DefaultRepo + "/releases/download/v1.8.8/" + ChecksumsAssetName:
			_, _ = fmt.Fprint(w, sumsBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withAPIBase(t, server.URL+"/api/v5")
	withWebPageBase(t, server.URL)

	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.8.7", "windows", "amd64")
	if err != nil || !info.HasUpdate {
		t.Fatalf("403 兜底检查更新失败: %+v err=%v", info, err)
	}
	saved, err := DownloadAndVerify(context.Background(), server.Client(), info, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("兜底直链下载与 SHA256 校验应通过，实得错误: %v", err)
	}
	gotBytes, readErr := os.ReadFile(saved)
	if readErr != nil || string(gotBytes) != string(packageBytes) {
		t.Fatalf("下载落地文件内容不一致: err=%v", readErr)
	}
}

func TestWebFallbackOnAPINetworkError(t *testing.T) {
	closedAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	closedURL := closedAPI.URL
	closedAPI.Close()

	webSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/"+DefaultOwner+"/"+DefaultRepo+"/releases/latest" {
			w.Header().Set("Location", webSrvLocation(r)+"/"+DefaultOwner+"/"+DefaultRepo+"/releases/tag/v2.0.0")
			w.WriteHeader(http.StatusFound)
			return
		}
		if r.URL.Path == "/"+DefaultOwner+"/"+DefaultRepo+"/releases/tag/v2.0.0" {
			w.WriteHeader(http.StatusOK)
			return
		}
		http.NotFound(w, r)
	}))
	defer webSrv.Close()

	withAPIBase(t, closedURL)
	withWebPageBase(t, webSrv.URL)

	rel, err := FetchLatestRelease(context.Background(), webSrv.Client(), DefaultOwner, DefaultRepo)
	if err != nil || rel.TagName != "v2.0.0" || !rel.fromWeb {
		t.Fatalf("API 连接失败时应回退网页拿到 v2.0.0: rel=%+v err=%v", rel, err)
	}
}

// webSrvLocation 从测试请求推导本地服务器根地址（避免闭包引用未赋值 server 变量）
func webSrvLocation(r *http.Request) string {
	return "http://" + r.Host
}

// #endregion

// #region 网页兜底安全与格式校验测试

func TestWebRedirectDomainAllowlist(t *testing.T) {
	mustURL := func(raw string) *url.URL {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("测试 URL 非法 %q: %v", raw, err)
		}
		return u
	}
	allowed := []string{
		"https://gitee.com/a/b/releases/tag/v1.0.0",
		"https://foo.gitee.com/a/b/releases/tag/v1.0.0",
		"http://127.0.0.1:18080/a/b/releases/tag/v1.0.0",
	}
	for _, raw := range allowed {
		if !isTrustedWebRedirectURL(mustURL(raw)) {
			t.Errorf("可信地址被误拒: %s", raw)
		}
	}
	denied := []string{
		"http://gitee.com/a/b",
		"https://evil.example.com/a/b",
		"https://gitee.com.evil.example/a/b",
		"https://evilgitee.com/a/b",
		"http://192.0.2.1/a/b",
		"ftp://gitee.com/a/b",
	}
	for _, raw := range denied {
		if isTrustedWebRedirectURL(mustURL(raw)) {
			t.Errorf("不可信地址被误放行: %s", raw)
		}
	}
}

func TestWebFallbackBlocksUntrustedRedirectWithoutRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Location", "https://gitee.com.evil.invalid/steal")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	withAPIBase(t, srv.URL+"/api")
	withWebPageBase(t, srv.URL)

	_, err := FetchLatestRelease(context.Background(), &http.Client{Timeout: 2 * time.Second}, DefaultOwner, DefaultRepo)
	if err == nil || !strings.Contains(err.Error(), "不可信") {
		t.Fatalf("跳转到非 gitee.com 后缀的欺骗域名时必须在 CheckRedirect 阶段按不可信拦截，实得: %v", err)
	}
}

func TestWebFallbackRejectsInvalidTagOrMissingMarker(t *testing.T) {
	for _, targetPath := range []string{
		"/zeng-linrong/monsters/releases",                   // 无 /releases/tag/ 标记
		"/zeng-linrong/monsters/releases/tag/not-a-version", // 非法版本号
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/zeng-linrong/monsters/releases/latest" {
				w.Header().Set("Location", "http://"+r.Host+targetPath)
				w.WriteHeader(http.StatusFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		withAPIBase(t, srv.URL+"/api")
		withWebPageBase(t, srv.URL)
		if _, err := FetchLatestRelease(context.Background(), srv.Client(), DefaultOwner, DefaultRepo); err == nil {
			t.Errorf("非法网页跳转目标 %q 应返回错误", targetPath)
		}
		srv.Close()
	}
}

func TestOfflineAPITestDoesNotHitRealWebFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	withAPIBase(t, srv.URL)
	// 不设置 webPageBaseURL（保持生产默认 https://gitee.com），测试只改 apiBaseURL 时必须返回原始 API 错误不访问外网
	_, err := FetchLatestRelease(context.Background(), srv.Client(), DefaultOwner, DefaultRepo)
	if err == nil || err.Error() != "更新服务器返回异常状态码: 403" {
		t.Errorf("仅替换 apiBaseURL 的离线测试应返回原始 403 错误，实得 %v", err)
	}
}

// #endregion
