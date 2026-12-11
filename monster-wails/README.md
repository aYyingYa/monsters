# Monster 怪物计数器（Wails 桌面版）

由原 React + localForage 浏览器应用重写为 **Go + Wails v2** 桌面应用：业务规则全部下沉 Go（级联、计时器、高亮、统计、脱敏、校验），前端仅负责渲染与瞬时交互，数据以 JSON 文件持久化到用户配置目录。

## 技术栈

- **后端**：Go 1.27 + Wails v2（绑定层 `app.go` + 领域层 `internal/domain` + 存储层 `internal/storage`）
- **前端**：React 19 + TypeScript 6 + Ant Design 6 + Vite 8（`frontend/`，平移自原项目）
- **持久化**：JSON 文件原子写入（`~/Library/Application Support/monster/`）
  - `dates.json` 日期索引、`file_YYYY-MM-DD.json` 每日怪物记录
  - `history.json` 名称历史映射 + 键序 + 级联默认值、`accounts.json` 账号记录
- **剪贴板**：文本走 Wails Runtime，截图 PNG 走 `golang.design/x/clipboard`

## 分层约定

| 层 | 职责 |
| --- | --- |
| Go `internal/domain` | 级联取值、高亮判定（凌晨 4 点日界）、统计文案、脱敏、表单校验、计时器状态机（全部含单测） |
| Go `internal/storage` | JSON 文件读写、日期索引维护、旧版脏数据清洗 |
| Go `app.go` | Wails 绑定方法（约 30 个），编排存储与领域逻辑 |
| 前端 hooks | Go 状态的镜像同步、计时数字本地插值显示、antd 表单即时校验 |
| 前端组件 | 纯渲染；统计卡片/账号卡片的全部文案由 Go 算好下发 |

## 开发

```bash
# 安装前端依赖（统一 Yarn）
cd frontend && yarn install && cd ..

# 开发模式（热更新）
wails dev

# 三端一键构建（在仓库任意目录执行：并行构建 Web 前端 dist/、Windows exe+zip、macOS app 并注入本地化目录）
# 构建前会自动校验各端版本号一致，结束后自动还原 yarn.lock 并清理 package-lock.json
./monster-wails/build.sh
```

## 测试与检查

```bash
# Go：格式化 + 静态检查 + 单元测试
gofmt -l . && go vet ./... && go test ./...

# 前端：类型检查 + ESLint + 单元测试
cd frontend
npx tsc -b
npx eslint src vite.config.ts
yarn test
```

## 功能

- 锄地页：按游戏日期（凌晨 4 点换日）记录怪物击杀，类型/名称/数量三级级联（默认值 + 最近使用双体系），计时器（开始/暂停/继续/结束/取消、不计用时补录），小怪 2000 / 精英 400 上限统计卡片（剩余、车数预估、本世界已无名单、点击复制进度、卡片截图入剪贴板），记录表格增删改 + 筛选排序。
- 呱唧地页：账号卡片增删改查（uid/账号名/账号/密码），点击复制 uid / uid+账号名 / 账号+密码，账号脱敏展示，额外信息按规则高亮（当天起/次日起/每周星期，锚定保存时间，每分钟重算）。

## 自动更新与发版

应用启动 3 秒后自动静默检查 Gitee Releases（默认 `aYyingYa/monsters`，可在设置页关闭），也可在「设置 → 关于与更新」手动检查更新。发现新版本时弹窗展示更新日志，支持忽略该版本或一键下载、SHA256 校验、自动替换并重启。

发布新版本时，先执行 `./monster-wails/build.sh` 构建产物（生成 Windows zip、`monster-wails-macos-arm64.zip` 与 `checksums.txt`），再执行一键发版脚本：

```bash
# 方式一：终端隐藏输入令牌（推荐，令牌不进入 shell 历史）
./monster-wails/release.sh

# 方式二：通过环境变量传入令牌
GITEE_TOKEN=<你的私人令牌> ./monster-wails/release.sh
```

脚本会自动获取 Gitee 用户名（若仓库不存在则自动创建**公开仓库**）、同步 `internal/updater/gitee.go` 的 `DefaultOwner`、按 `CHANGELOG.md` 当前版本段落创建/更新 Release，并上传 `monster-wails-windows-amd64.zip`、`monster-wails-macos-arm64.zip`、`checksums.txt` 三个附件（同名附件自动覆盖）。也可手动在 Gitee 网页上传这三个文件。

## 更新历史

版本变更记录见根目录 [CHANGELOG.md](../CHANGELOG.md)。
