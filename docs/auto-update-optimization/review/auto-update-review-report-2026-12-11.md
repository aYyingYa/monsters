# CR 汇总报告

## 1. 变更总结
- 路由：local（`ddf0e29..HEAD`，v1.2.5 ~ v1.3.0）；栈：混合栈（Go 后端 + React/TS 前端 + Shell/ObjC 原生桥接）
- 审查覆盖度：完整（56 个变更文件，无截断）
- 功能变更点：卡片截图 4 倍光栅化；macOS 窗口关闭/应用退出分离与 Dock 唤回；Gitee Releases 自动更新（启动静默检查、手动检查、全局更新弹窗、SHA256 校验下载、双端自动替换重启）；`build.sh` / `release.sh` / `release.command` 构建发版工具链。

## 2. Bug 检测
- 问题数：P0 0 / P1 2 / P2 2
- 关键问题：
  1. [P1] `monster-wails/internal/updater/gitee.go:64`：`NewHTTPClient` 的 8s 总超时同时用于 `DownloadAndVerify`，Go `http.Client.Timeout` 覆盖响应体读取全程，慢速网络下载更新包超过 8s 会被中断。
  2. [P1] `monster-wails/release.sh:179`：`sync_gitee_owner_constant` 在校验/打包产物之后执行，若 `DefaultOwner` 被修改，`build/bin` 中已打好的 zip 仍内置旧 Owner。
  3. [P2] `monster-wails/internal/updater/apply_windows.go:26`：`:wait_exit` 无最大重试上限，若 PID 被系统复用会一直等待。
  4. [P2] `monster-wails/internal/updater/gitee.go:80`：`/releases/latest` 缺少列表接口回退，极端情况下（如仅预发布版）容错不足。
- 空指针、数组越界、资源泄漏、并发问题、SQL 注入、XSS、类型转换错误、内存泄漏、引用不存在的方法：未发现新增问题。

## 3. 规范检查
- 状态：✅ 通过
- `tsc --noEmit`、`eslint`、`gofmt`、`go vet`、`go test` 全部通过；前端遵循单一 `const` 链、`#region`、JSDoc、无 `any`。

## 4. 专项扫描（触发式）
- 影响范围：公共契约 `AppSettings` 新增 `autoCheckUpdate` / `ignoredUpdateVersion`（兼容旧配置反序列化），`App` 新增 3 个绑定方法，`window.runtime` 扩展 `BrowserOpenURL`；影响等级：中（向后兼容，已有测试同步更新）。
- 安全性：未发现硬编码密钥/Token；自动更新强制校验 SHA256、限制 200MB 包体、防 ZipSlip、仅允许快照 URL、外链限制 `https://gitee.com/`，更新日志纯文本渲染防 XSS。
- 需求一致性：与用户确认的「Gitee Releases + 启动自动检查 + 手动检查 + 弹窗提示 + 全自动下载替换重启」一致。

## 5. 未执行检查项声明
- knip 未使用导出检测：项目未安装 knip，`npx --no-install` 退出码 1，未临时下载。

## 6. 改动质量评分（diff-scorer）

| 维度 | 权重 | 得分(0~4) | 加权 | 说明 |
|------|------|-----------|------|------|
| 正确性 | 30% | 3 | 22.5 | `gitee.go:64` 与 `release.sh:179` 两处 P1 局部逻辑时序/超时问题 |
| 代码合理度 | 20% | 4 | 20 | 分层清晰，快照 URL 防任意下载，平台构建标签隔离 |
| 健壮性 | 20% | 3 | 15 | `apply_windows.go:26` 等待循环无上限、`gitee.go:80` 缺回退（P2） |
| 代码冗余度 | 15% | 4 | 15 | 抽取 `cleanupBeforeQuit`、`showAppWindow` 消除重复 |
| 可读性 | 15% | 4 | 15 | 中文注释、`#region`、语义化命名，ESLint 零告警 |
| 性能（触发式） | 专项扣分 | 0 | 0 | 不涉及 |
| 安全性（触发式） | 专项扣分 | 0 | 0 | 敏感信息与更新链路安全校验完备，不扣分 |

- **总分：87.5/100（等级：优）**；评分覆盖度：完整；阻断项：无。

## 7. 总体评估
- P0 0 个 / P1 2 个 / P2 2 个
- 综合结论：**修复后可交付**（修复 2 个 P1 与 2 个 P2 优化项后发布 v1.3.1）
