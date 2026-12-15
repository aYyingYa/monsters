package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// #region 累计更新日志测试

func serveReleaseNotes(t *testing.T, latest release, history []release) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(request.URL.Path, "/latest") {
			_ = json.NewEncoder(writer).Encode(latest)
			return
		}
		_ = json.NewEncoder(writer).Encode(history)
	}))
	t.Cleanup(server.Close)
	withAPIBase(t, server.URL)
	return server
}

func TestCheckCumulativeReleaseNotes(t *testing.T) {
	latest := release{
		TagName: "v1.6.0", Name: "Monster v1.6.0", Body: "### 新增\n- 显示隐藏主窗口",
		CreatedAt: "2026-12-14T12:00:00+08:00",
		Assets: []Asset{
			{Name: "monster-wails-macos-arm64.zip", BrowserDownloadURL: "https://example.com/1.6.zip"},
			{Name: ChecksumsAssetName, BrowserDownloadURL: "https://example.com/checksums.txt"},
		},
	}
	history := []release{
		{TagName: "v1.4.0", Body: "### 新增\n- 重置计时"},
		{TagName: "v1.3.0", Body: "已安装版本"},
		{TagName: "v1.6.0", Body: "列表中的目标版本"},
		{TagName: "v1.7.0", Body: "超出目标版本"},
		{TagName: "1.5.0", Body: "### 新增\n- 切换本世界"},
		{TagName: "v1.5.0", Body: "重复版本"},
		{TagName: "v1.3.9", Body: "### 优化\n- 浮窗进程退出"},
		{TagName: "v1.2.6", Body: "更早版本"},
		{TagName: "v1.5.1-beta.1", Body: "未标记的预发布版"},
		{TagName: "v1.5.2", Prerelease: true, Body: "标记的预发布版"},
		{TagName: "nightly", Body: "非法版本"},
	}
	for _, test := range []struct {
		name    string
		current string
		want    string
	}{
		{
			name: "跨版本升级包含补丁版本", current: "1.3.0",
			want: "## v1.6.0\n\n### 新增\n- 显示隐藏主窗口\n\n## v1.5.0\n\n### 新增\n- 切换本世界\n\n## v1.4.0\n\n### 新增\n- 重置计时\n\n## v1.3.9\n\n### 优化\n- 浮窗进程退出",
		},
		{
			name: "相邻版本升级", current: "v1.5.0",
			want: "## v1.6.0\n\n### 新增\n- 显示隐藏主窗口",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := serveReleaseNotes(t, latest, history)
			info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, test.current, "darwin", "arm64")
			if err != nil {
				t.Fatal(err)
			}
			if info.ReleaseNotes != test.want {
				t.Fatalf("累计日志 = %q，期望 %q", info.ReleaseNotes, test.want)
			}
			if !info.HasUpdate || info.LatestVersion != latest.TagName || info.ReleaseName != latest.Name || info.PublishedAt != latest.CreatedAt {
				t.Fatalf("目标版本信息错误: %+v", info)
			}
			if info.DownloadURL != latest.Assets[0].BrowserDownloadURL || info.ChecksumsURL != latest.Assets[1].BrowserDownloadURL {
				t.Fatalf("下载信息应来自目标版本: %+v", info)
			}
		})
	}
}

func TestCheckReleaseNotesVersionOrder(t *testing.T) {
	latest := release{TagName: "v1.10.0", Body: "最新版本"}
	server := serveReleaseNotes(t, latest, []release{
		{TagName: "v1.9.0", Body: "历史版本"},
		{TagName: "v1.8.0", Body: "已安装版本"},
	})
	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.8.0", "darwin", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if want := "## v1.10.0\n\n最新版本\n\n## v1.9.0\n\n历史版本"; info.ReleaseNotes != want {
		t.Fatalf("应按数值比较版本: %q", info.ReleaseNotes)
	}
}

func TestCheckReleaseNotesPagination(t *testing.T) {
	for _, emptyLastPage := range []bool{false, true} {
		t.Run(fmt.Sprintf("末页为空=%t", emptyLastPage), func(t *testing.T) {
			pages := 0
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				if strings.HasSuffix(request.URL.Path, "/latest") {
					_ = json.NewEncoder(writer).Encode(release{TagName: "v1.6.0", Body: "最新版本"})
					return
				}
				pages++
				if request.URL.Query().Get("direction") != "desc" || request.URL.Query().Get("per_page") != strconv.Itoa(releaseHistoryPageSize) || request.URL.Query().Get("page") != strconv.Itoa(pages) {
					t.Errorf("分页参数错误: %s", request.URL.RawQuery)
				}
				list := []release{}
				if pages == 1 {
					list = make([]release, releaseHistoryPageSize)
					for index := range list {
						list[index] = release{TagName: "v1.2.0", Body: "更早版本"}
					}
					list[0] = release{TagName: "v1.5.0", Body: "第一页版本"}
				} else if !emptyLastPage {
					list = []release{{TagName: "v1.4.0", Body: "第二页版本"}, {TagName: "v1.5.0", Body: "跨页重复"}}
				}
				_ = json.NewEncoder(writer).Encode(list)
			}))
			defer server.Close()
			withAPIBase(t, server.URL)
			info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.3.0", "darwin", "arm64")
			if err != nil {
				t.Fatal(err)
			}
			want := "## v1.6.0\n\n最新版本\n\n## v1.5.0\n\n第一页版本"
			if !emptyLastPage {
				want += "\n\n## v1.4.0\n\n第二页版本"
			}
			if pages != 2 || info.ReleaseNotes != want {
				t.Fatalf("分页次数=%d，日志=%q", pages, info.ReleaseNotes)
			}
		})
	}
}

func TestCheckReleaseNotesFallback(t *testing.T) {
	for _, test := range []struct {
		name      string
		status    int
		response  string
		fullPages int
	}{
		{name: "历史服务器错误", status: http.StatusInternalServerError},
		{name: "历史响应格式错误", status: http.StatusOK, response: "invalid json"},
		{name: "历史响应被截断", status: http.StatusOK, response: `[{"body":"` + strings.Repeat("x", maxResponseBytes) + `"}]`},
		{name: "历史响应为 null", status: http.StatusOK, response: "null"},
		{name: "第二页获取失败", status: http.StatusServiceUnavailable, fullPages: 1},
		{name: "超过分页上限", fullPages: releaseHistoryMaxPages},
	} {
		t.Run(test.name, func(t *testing.T) {
			pages := 0
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Set("Content-Type", "application/json")
				if strings.HasSuffix(request.URL.Path, "/latest") {
					_ = json.NewEncoder(writer).Encode(release{
						TagName: "v1.6.0", Body: "目标版本日志",
						Assets: []Asset{{Name: "monster-wails-macos-arm64.zip", BrowserDownloadURL: "https://example.com/1.6.zip"}},
					})
					return
				}
				pages++
				if pages <= test.fullPages {
					list := make([]release, releaseHistoryPageSize)
					for index := range list {
						list[index] = release{TagName: "v1.5.0", Body: "部分历史日志"}
					}
					_ = json.NewEncoder(writer).Encode(list)
					return
				}
				writer.WriteHeader(test.status)
				_, _ = fmt.Fprint(writer, test.response)
			}))
			defer server.Close()
			withAPIBase(t, server.URL)
			info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.3.0", "darwin", "arm64")
			if err != nil {
				t.Fatalf("历史日志失败应保留更新结果: %v", err)
			}
			want := incompleteReleaseNotes + "\n\n## v1.6.0\n\n目标版本日志"
			if !info.HasUpdate || info.DownloadURL == "" || info.ReleaseNotes != want {
				t.Fatalf("历史日志失败回退错误: %+v", info)
			}
			if test.fullPages == releaseHistoryMaxPages && pages != releaseHistoryMaxPages {
				t.Fatalf("分页未受上限约束: %d", pages)
			}
		})
	}
}

func TestCheckReleaseNotesTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/latest") {
			_ = json.NewEncoder(writer).Encode(release{TagName: "v1.6.0", Body: "目标版本日志"})
			return
		}
		<-request.Context().Done()
	}))
	defer server.Close()
	withAPIBase(t, server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	info, err := Check(ctx, server.Client(), DefaultOwner, DefaultRepo, "1.3.0", "darwin", "arm64")
	if err != nil || !info.HasUpdate || !strings.Contains(info.ReleaseNotes, incompleteReleaseNotes) {
		t.Fatalf("历史请求超时回退错误: %+v, %v", info, err)
	}
}

func TestCheckEmptyReleaseNotes(t *testing.T) {
	server := serveReleaseNotes(t, release{TagName: "v1.6.0", Body: "  "}, []release{
		{TagName: "v1.5.0", Body: "\n"},
	})
	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.4.0", "darwin", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	want := "## v1.6.0\n\n" + emptyReleaseNotes + "\n\n## v1.5.0\n\n" + emptyReleaseNotes
	if info.ReleaseNotes != want {
		t.Fatalf("空日志占位错误: %q", info.ReleaseNotes)
	}
}

func TestCheckNoUpdateSkipsReleaseHistory(t *testing.T) {
	for _, current := range []string{"1.6.0", "1.7.0", "invalid"} {
		t.Run(current, func(t *testing.T) {
			historyRequests := 0
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				if strings.HasSuffix(request.URL.Path, "/latest") {
					_ = json.NewEncoder(writer).Encode(release{TagName: "v1.6.0", Body: "目标版本日志"})
					return
				}
				historyRequests++
				http.Error(writer, "不应查询历史", http.StatusInternalServerError)
			}))
			defer server.Close()
			withAPIBase(t, server.URL)
			info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, current, "darwin", "arm64")
			if err != nil || info.HasUpdate || historyRequests != 0 || info.ReleaseNotes != "目标版本日志" {
				t.Fatalf("没有更新时的查询结果错误: %+v, %v, 历史查询=%d", info, err, historyRequests)
			}
		})
	}
}

func TestCheckReleaseNotesLatestFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/latest") {
			_, _ = fmt.Fprint(writer, "null")
			return
		}
		_ = json.NewEncoder(writer).Encode([]release{
			{TagName: "v1.6.0", Body: "目标版本日志"},
			{TagName: "v1.5.0", Body: "历史日志"},
		})
	}))
	defer server.Close()
	withAPIBase(t, server.URL)
	info, err := Check(context.Background(), server.Client(), DefaultOwner, DefaultRepo, "1.4.0", "darwin", "arm64")
	if err != nil || info.ReleaseNotes != "## v1.6.0\n\n目标版本日志\n\n## v1.5.0\n\n历史日志" {
		t.Fatalf("latest 接口回退后累计日志错误: %+v, %v", info, err)
	}
}

// #endregion
