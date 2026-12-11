package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// #region 更新包下载与 SHA256 校验

const (
	// maxPackageBytes 更新包最大允许字节数（200MB，防止异常响应撑爆磁盘）
	maxPackageBytes = 200 << 20
	// maxChecksumBytes 校验文件最大字节数（1MB）
	maxChecksumBytes = 1 << 20
)

// FetchExpectedSHA256 从 checksums.txt 中读取指定文件名的 SHA256 摘要
func FetchExpectedSHA256(ctx context.Context, client *http.Client, checksumsURL, assetName string) (string, error) {
	if strings.TrimSpace(checksumsURL) == "" {
		return "", fmt.Errorf("更新包缺少 SHA256 校验文件（%s），已取消自动更新", ChecksumsAssetName)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumsURL, nil)
	if err != nil {
		return "", fmt.Errorf("构造校验请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "monster-wails-updater")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载校验文件失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载校验文件返回状态码: %d", resp.StatusCode)
	}
	scanner := bufio.NewScanner(io.LimitReader(resp.Body, maxChecksumBytes))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == assetName {
			digest := strings.ToLower(fields[0])
			if len(digest) != sha256.Size*2 {
				return "", fmt.Errorf("校验文件中 %s 的 SHA256 格式非法", assetName)
			}
			if _, err := hex.DecodeString(digest); err != nil {
				return "", fmt.Errorf("校验文件中 %s 的 SHA256 格式非法", assetName)
			}
			return digest, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("读取校验文件失败: %w", err)
	}
	return "", fmt.Errorf("校验文件中未找到 %s 的 SHA256 记录", assetName)
}

// DownloadAndVerify 下载更新包到 destDir，边下载边汇报进度并校验 SHA256，返回校验通过的本地文件路径
func DownloadAndVerify(ctx context.Context, client *http.Client, info UpdateInfo, destDir string, onProgress func(percent int)) (string, error) {
	if info.DownloadURL == "" || info.AssetName == "" {
		return "", fmt.Errorf("当前平台暂无匹配的自动更新包，请前往下载页手动更新")
	}
	expectedSHA, err := FetchExpectedSHA256(ctx, client, info.ChecksumsURL, info.AssetName)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", fmt.Errorf("创建更新临时目录失败: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.DownloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("构造下载请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "monster-wails-updater")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新包失败: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包返回状态码: %d", resp.StatusCode)
	}
	if resp.ContentLength > maxPackageBytes {
		return "", fmt.Errorf("更新包体积超出安全上限")
	}

	partPath := filepath.Join(destDir, info.AssetName+".part")
	finalPath := filepath.Join(destDir, info.AssetName)
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", fmt.Errorf("创建临时更新文件失败: %w", err)
	}
	hasher := sha256.New()
	reader := io.LimitReader(resp.Body, maxPackageBytes+1)
	written, copyErr := copyWithProgress(file, io.TeeReader(reader, hasher), resp.ContentLength, onProgress)
	closeErr := file.Close()
	if copyErr != nil {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("写入更新包失败: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("保存更新包失败: %w", closeErr)
	}
	if written > maxPackageBytes {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("更新包体积超出安全上限")
	}
	actualSHA := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualSHA, expectedSHA) {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("更新包 SHA256 校验失败，文件可能已损坏")
	}
	if err := os.Rename(partPath, finalPath); err != nil {
		_ = os.Remove(partPath)
		return "", fmt.Errorf("保存更新包失败: %w", err)
	}
	return finalPath, nil
}

// copyWithProgress 拷贝数据并按总大小回调进度百分比（0~100）
func copyWithProgress(dst io.Writer, src io.Reader, total int64, onProgress func(int)) (int64, error) {
	buf := make([]byte, 32*1024)
	var written int64
	lastPercent := -1
	for {
		nr, rerr := src.Read(buf)
		if nr > 0 {
			nw, werr := dst.Write(buf[:nr])
			written += int64(nw)
			if werr != nil {
				return written, werr
			}
			if nr != nw {
				return written, io.ErrShortWrite
			}
			if total > 0 && onProgress != nil {
				percent := int(written * 100 / total)
				if percent > 100 {
					percent = 100
				}
				if percent != lastPercent {
					lastPercent = percent
					onProgress(percent)
				}
			}
		}
		if rerr == io.EOF {
			return written, nil
		}
		if rerr != nil {
			return written, rerr
		}
	}
}

// #endregion
