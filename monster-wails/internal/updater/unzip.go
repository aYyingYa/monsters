package updater

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// #region 更新包解压（防 ZipSlip 目录穿越）

// StagePackage 将校验通过的 zip 更新包解压到独立临时目录并清理已下载的 zip，返回暂存目录路径
func StagePackage(zipPath string) (string, error) {
	stagingDir := filepath.Join(os.TempDir(), fmt.Sprintf("monster-update-%d", time.Now().UnixNano()))
	if err := unzipToDir(zipPath, filepath.Join(stagingDir, "payload")); err != nil {
		_ = os.RemoveAll(stagingDir)
		return "", err
	}
	_ = os.Remove(zipPath)
	_ = os.Remove(filepath.Dir(zipPath))
	return stagingDir, nil
}

// unzipToDir 解压 zip 到目标目录，逐条校验路径防止 ZipSlip 攻击
func unzipToDir(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开更新压缩包失败: %w", err)
	}
	defer func() { _ = reader.Close() }()
	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return fmt.Errorf("创建解压目录失败: %w", err)
	}
	for _, entry := range reader.File {
		targetPath := filepath.Join(cleanDest, entry.Name)
		if targetPath != cleanDest && !strings.HasPrefix(targetPath, cleanDest+string(os.PathSeparator)) {
			return fmt.Errorf("压缩包包含非法路径，已中止更新: %s", entry.Name)
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}
			continue
		}
		if err := extractZipEntry(entry, targetPath); err != nil {
			return err
		}
	}
	return nil
}

// extractZipEntry 解压单个文件条目并保留可执行权限
func extractZipEntry(entry *zip.File, targetPath string) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return fmt.Errorf("创建文件目录失败: %w", err)
	}
	src, err := entry.Open()
	if err != nil {
		return fmt.Errorf("读取压缩包条目失败: %w", err)
	}
	defer func() { _ = src.Close() }()
	dst, err := os.OpenFile(targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, entry.Mode().Perm()|0o600)
	if err != nil {
		return fmt.Errorf("写入解压文件失败: %w", err)
	}
	_, copyErr := io.Copy(dst, io.LimitReader(src, maxPackageBytes))
	closeErr := dst.Close()
	if copyErr != nil {
		return fmt.Errorf("解压文件失败: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("保存解压文件失败: %w", closeErr)
	}
	return nil
}

// #endregion
