package main

import (
	"context"
	"fmt"
	"sync"

	"golang.design/x/clipboard"
)

// #region 图片剪贴板

var (
	// clipboardInitOnce 剪贴板初始化仅执行一次
	clipboardInitOnce sync.Once
	// clipboardInitErr 剪贴板初始化错误（初始化失败后持续返回）
	clipboardInitErr error
)

// writeImageToClipboard 将 PNG 图片字节写入系统剪贴板
func writeImageToClipboard(ctx context.Context, pngBytes []byte) error {
	clipboardInitOnce.Do(func() {
		clipboardInitErr = clipboard.Init()
	})
	if clipboardInitErr != nil {
		return fmt.Errorf("剪贴板初始化失败: %w", clipboardInitErr)
	}
	if len(pngBytes) == 0 {
		return fmt.Errorf("图片数据为空")
	}
	if _, err := clipboard.Write(ctx, clipboard.FmtImage, pngBytes); err != nil {
		return fmt.Errorf("写入剪贴板失败: %w", err)
	}
	return nil
}

// #endregion
