---
name: monster-release
description: Monster 项目专属 Gitee 发版流程。用户在本仓库要求“发版”“发布新版本”“发布 Monster”“打包发布”或执行 release.sh 时优先使用；通过现有 monster-wails/build.sh 构建，使用 monster-wails/release.sh 发布 Release 和安装包，完成版本同步、提交确认及远端下载校验。
risk_level: L3
exposure_status: exposed
---

# Monster 项目发版

## 执行入口

将本 skill 作为本仓库发版的首选流程，直接使用现有项目脚本。

- 构建入口：`monster-wails/build.sh`。
- 发布入口：`monster-wails/release.sh`。
- 版本说明：根目录 `CHANGELOG.md`。
- 更新服务：`monster-wails/internal/updater/gitee.go`。

通过 `git rev-parse --show-toplevel` 获取仓库根目录。本文所有仓库路径均相对于该根目录；每次执行命令都明确设置工作目录，避免依赖上一次 Shell 的 `cd`。

只有用户明确要求实际发版时才执行发布脚本；创建或维护 skill 时执行格式检查、脚本语法检查和只读核验。

## 1. 核对分支与发布目标

1. 在每次代码读取、修改及 Git 操作前执行 `git branch --show-current`，使用实时结果核对用户指定的分支。
2. 执行 `git status --short`，记录已有修改及未跟踪文件；划分本次发版文件和用户已有工作。
3. 阅读 `monster-wails/build.sh`、`monster-wails/release.sh`、版本配置及目标版本的更新日志，按当前脚本行为执行。
4. 从 `gitee.go` 的 `DefaultOwner`、`DefaultRepo` 获取客户端更新仓库；发布脚本默认使用令牌所属账号和仓库名 `monsters`。
5. 核对 Gitee 仓库状态、最新 Release 和目标标签。若目标版本已有 Release，先确认是否覆盖；脚本重跑会删除同名旧附件再上传。
6. 若需要新建仓库、将私有仓库公开，或发布账号与客户端默认仓库不一致，先向用户确认目标和变更范围。

本项目的远端发布动作由 `release.sh` 完成。仅当用户明确指定青蝉或贝壳云发布时，再按其指定平台选择对应 skill。

## 2. 验证发布认证

- 从当前执行环境读取 `GITEE_TOKEN`，只报告是否配置，禁止打印令牌。
- 使用 Gitee `/api/v5/user` 接口核对令牌所属账号，只输出必要的账号信息。
- 核对可选变量 `GITEE_OWNER`、`GITEE_REPO`；实际发版默认使用 `https://gitee.com/api/v5`，自定义 `GITEE_API_BASE` 需确认其用途和地址。
- 令牌缺失时，引导用户在自己的真实终端运行发布脚本，由脚本隐藏提示输入令牌；Agent 暂停远端操作，等待认证就绪。
- 令牌失效时停止发布并提示更新认证。禁止把令牌写入源码、skill、日志、提交信息或对话，也禁止搜索其他秘密文件获取令牌。

若用户确认更换发布账号，先同步 `gitee.go` 中的默认仓库配置并完成检查和构建，保证安装包指向正确更新仓库。

## 3. 同步版本与更新日志

1. 优先采用用户指定的目标版本；未指定时根据当前版本和待发布变更判断：`feat` 升次版本号，`fix` 升修订号。存在无法确定的版本策略时询问用户。
2. 修改前展示变更描述，并同步以下四处版本号：
   - `package.json` 的 `version`。
   - `monster-wails/frontend/package.json` 的 `version`。
   - `monster-wails/wails.json` 的 `info.productVersion`。
   - `monster-wails/main.go` 的 `appVersion`。
3. 在 `CHANGELOG.md` 顶部新增 `## [版本号] - 当地实际日期`，按新增、优化、修复记录本次真实变更。
4. 保持旧版本章节完整；发布脚本仅提取目标版本章节作为该 Release 的正文，客户端负责按升级区间汇总历史日志。
5. 同一文件的本次修改集中完成，检查所有版本号一致。

## 4. 检查与构建

先执行检查和测试，结果通过后再构建，避免同时运行重型测试与三端构建导致资源争用。

仓库根目录的 Web 静态检查：

```bash
npx tsc -b
npx eslint src vite.config.ts
```

在 `monster-wails/` 执行 Go 检查：

```bash
gofmt -l .
go vet ./...
go test ./...
```

在 `monster-wails/frontend/` 执行桌面前端检查和测试：

```bash
npx tsc -b
npx eslint src vite.config.ts
npm test -- --maxWorkers=2
```

- 使用 README 规定的 ESLint 范围；广域 `eslint .` 会包含生成的 `wailsjs` 文件，分别报告存量问题与本次新增问题。
- 若 Go 全量测试失败，先定位原因。macOS 的 `TestCarbonHotkey` 需要真实按键，`TestSetClickThroughOnRealWindows` 涉及原生窗口线程；仅在确认这些用例独立于本次变更后，才可排除已确认的原生用例复跑，并明确报告完整测试的限制。
- 本次变更相关测试必须通过。其他失败按事实报告，禁止扩大修改范围清理无关问题。

在仓库根目录执行唯一的标准构建命令：

```bash
./monster-wails/build.sh
```

脚本校验四处版本一致，构建 Web、Windows 和 macOS，并生成以下发布附件：

- `monster-wails/build/bin/monster-wails-windows-amd64.zip`。
- `monster-wails/build/bin/monster-wails-macos-arm64.zip`。
- `monster-wails/build/bin/checksums.txt`。

构建脚本会从 PATH 或 `~/go/bin/wails` 查找 Wails CLI，并自动还原桌面前端 `yarn.lock`、清理构建生成的 `package-lock.json`。

## 5. 核验产物与确认提交

1. 对两个 ZIP 重新计算 SHA256，与 `checksums.txt` 比较。
2. 打开 ZIP 核验安装包内的版本信息：
   - macOS：读取 `monster-wails.app/Contents/Info.plist` 的 `CFBundleShortVersionString`。使用 Python 解析时指定 `plistlib.FMT_XML`，兼容以 DOCTYPE 开头的 Wails plist。
   - Windows：核验 `monster.exe` 的文件版本资源。
3. 检查 `git status --short`，清理本次检查和构建产生的非必要临时文件。构建会更新已跟踪的 `monster-wails/frontend/package.json.md5`；按构建前记录恢复本次产生的指纹变动，保留用户原有内容。
4. 仅暂存本次发版文件，使用带语法高亮的 `git diff --cached` 检查全部提交内容，并执行 `git diff --cached --check`。
5. 完整展示提交信息草稿，再用 `AskUserQuestion` 获取本次提交确认，收到同意后执行 `git commit`。每次提交独立确认；禁止复用历史确认。
6. 用户要求推送时，单独展示待推送分支和提交范围，并再次取得当次确认。提交信息禁止添加 Co-Authored-By 尾行。

提交信息示例，替换为本次实际版本和变更：

```text
chore(release): 发布 vX.Y.Z

- 同步 Web、桌面前端、Go 和 Wails 应用版本号
- 补充本次版本更新日志
```

## 6. 执行发布

在仓库根目录执行现有发布脚本：

```bash
./monster-wails/release.sh
```

脚本验证构建产物、创建或更新目标 Release，上传 Windows ZIP、macOS ZIP 和 `checksums.txt`。

- 发布期间报告创建 Release、上传附件及失败原因，避免把脚本的中间输出当作最终成功。
- 失败后先读取远端 Release 和附件状态，判断哪些操作已经生效，再决定如何恢复。
- 在覆盖已有 Release 或重传同名附件前，确认删除旧附件的影响和用户授权。

## 7. 验证远端终态

1. 匿名查询 Releases 最新版本接口及目标标签接口，确认目标版本已发布且最新版本符合预期。
2. 将远端 Release 正文与 `CHANGELOG.md` 的目标版本章节比较。
3. 确认三个附件齐全，使用 `monster-wails-updater` User-Agent 匿名下载三个附件，逐一与本地构建内容比较 SHA256。
4. 检查工作区状态并清理本次产生的临时文件。
5. 完成后给出目标版本、Release 页面链接、本地发版提交号，以及测试、构建和远端下载校验结果。
6. 任何终态验证受阻时，明确已验证的范围和剩余步骤，禁止宣称完整发布验证通过。
