# CR 汇总报告

## 1. 变更总结

- **路由**：`local`（本地工作区相对 `HEAD` 的未提交改动）；`main` 与 `origin/main` 同步（`0 ahead / 0 behind`），无未推送提交混入。
- **技术栈**：后端 / 桌面原生（Go，Windows Win32 原生样式与跨平台 `internal/floating` 包）。变更文件中无前端 TS/TSX、Java 文件。
- **规范基准说明**：`issue-detector` 兜底后端规范为 Java/Spring/MyBatis 体系；本次按优先级采用**项目 Go 既有风格 + 影宝专属 AGENTS 规范 + 通用异常/安全/边界检查项**，Java/Spring/MyBatis 专属条目逐项声明「不涉及」。前端设计规范专项因无 React/Ant Design 界面改动不触发；无 PRD 文档，需求一致性按用户指令与代码注释声明的目标核对。
- **审查覆盖度**：完整（`mode=local`、`truncated=false`；初审 3 文件 / 5 个 `@@` hunk / 59 改动行，复审 3 文件 / 9 个 `@@` hunk / 245 改动行，全部送审）。
- **文件统计**：新增 0、修改 3、删除 0（均为代码文件；本报告为审查产物）。发版所需的四处版本号与 `CHANGELOG.md` 在本报告之后按发版技能单独同步与核验。
  - `monster-wails/internal/floating/floating_windows.go`（modified）
  - `monster-wails/internal/floating/style.go`（modified）
  - `monster-wails/internal/floating/style_test.go`（modified）
- **功能变更点**：
  1. 穿透切换改为只切 `WS_EX_TRANSPARENT`、主动清理 `WS_EX_LAYERED`，保留 `WS_EX_NOREDIRECTIONBITMAP` 的 DirectComposition 透明合成路径，避免动态叠加未初始化的分层样式导致外部 WGC `CreateForWindow` 报 `E_INVALIDARG(0x80070057)`。
  2. `SetClickThrough` 写入后检查 `SetWindowPos` 返回值并回读 `WS_EX_TRANSPARENT`/`WS_EX_LAYERED` 位，失败返回 `error` 供看门狗重试。
  3. 窗口枚举改为包级唯一静态回调 + `lParam` 透传查找上下文，消除高频拖动下 `syscall.NewCallback` 闭包注册槽位耗尽导致进程崩溃的存量隐患。
  4. 单元测试改为表驱动精确断言，覆盖干净态开/关穿透、历史分层残留清理、`APPWINDOW`/`TOOLWINDOW` 转换及回读掩码判定。

### 1.1 分模块全量审查结果

| 模块 / 范围 | 结论 | 说明 |
| --- | --- | --- |
| 纯样式计算 `style.go` | 通过 | `clickThroughExStyle` 纯函数设计合理；已核实 Wails v2.17.2 `window.go:68-77` 在 `WindowIsTranslucent` 时只加 `WS_EX_NOREDIRECTIONBITMAP`，`EnableTranslucency` 走 DWM backdrop，不主动设 `WS_EX_LAYERED`，清理残留分层位回到初始合成路径，安全。微软文档与社区实证均确认单独 `WS_EX_TRANSPARENT` 可整窗透传鼠标事件。 |
| Windows 原生层 `floating_windows.go` | 问题已全部修复 | 修复存量 P0 回调槽位泄漏、本次 P1 原生写入吞错；静态回调经 Go 运行时源码确认支持 `abi.UnsafePointer` 参数，`go vet`（含 `unsafeptr`）macOS/Windows 双侧通过。 |
| 跨平台纯函数测试 `style_test.go` | 通过 | 去除常量遮蔽与错误 `#region` 归属，补齐中文函数注释与边界用例，macOS 实跑全部通过。 |
| macOS 原生层 `floating_darwin.go` / `.m` / `.h` | 通过（未改动） | 非主线程 `dispatch_sync` 切主队列、主线程直接执行，线程模型正确；`isFloatingWindowStyleMask` 正确排除 Titled 主窗口；真实 AppKit 窗口穿透集成测试通过。 |
| 其他平台兜底 `floating_unsupported.go` | 通过（未改动） | 导出函数签名与其他平台一致，错误信息明确。 |
| 调用方与生命周期 `floating.go` / `app.go` / `main.go` | 通过（联动契约已闭环） | `SetClickThrough` 签名不变；`watchMainProcess`（`floating.go:254-261`）和启动恢复（`floating.go:208-214`）依赖 `error` 决定是否重试，本次补全原生失败返回后重试闭环真正生效。前端 `useFloatingDrag.ts:51-56` 经 `requestAnimationFrame` 高频调用 `SetWindowPosition`，不再泄漏回调槽位。 |

### 1.2 10 类 Bug 逐项检查（含未命中声明）

1. **空指针**：未命中原代码空指针问题；新增 `lParam == nil` 守卫（`floating_windows.go:90`），原有 `dpi <= 0` 回退 96 保留。
2. **数组越界**：未命中（无切片下标访问，仅操作 Win32 结构体字段）。
3. **资源泄漏**：**命中存量问题并修复**——原 `findFloatingWindowHandle` 每次创建闭包调用 `syscall.NewCallback`，Go 官方文档注明回调分配内存永不释放，运行时回调表 `cb_max=2000` 只增不减；现改为全局注册一次（`floating_windows.go:44`）。
4. **并发问题**：未命中数据竞争——新方案每次调用使用独立栈上 `windowSearchContext`，无跨调用共享可变字段；`EnumWindows` 回调同步执行并配 `runtime.KeepAlive`。
5. **SQL 注入**：不涉及（无 SQL）。
6. **XSS**：不涉及（无 HTML/DOM 富文本渲染）。
7. **类型转换错误**：未命中——`lParam` 参数类型直接用 `unsafe.Pointer` 避免 `uintptr` 强转指针的 vet 告警；`gwlExStyle` 保持运行期变量转 `uintptr` 防常量溢出；Windows 交叉 `go vet` 通过。
8. **内存泄漏**：同第 3 项回调表槽位及闭包上下文永久驻留问题，已修复。
9. **异步操作错误**：命中本次 P1（`SetClickThrough` 忽略原生结果导致看门狗误判成功），已修复。
10. **配置硬编码**：未命中敏感配置硬编码；测试局部重复字面量遮蔽常量已改为复用包级常量。

### 1.3 引用真实性验证（local 全仓库）

- 包内符号 `toToolWindowExStyle`、`clickThroughExStyle`、`clickThroughStyleApplied`、`clickThroughStyleMask`、`wsExLayered`、`wsExTransparent`、`enumFloatingWindowsCallback`、`windowSearchContext` 均已定义且签名匹配调用点。
- 跨包调用方 `monster-wails/floating.go:209,256`、`monster-wails/app.go:1209` 调用的 `floating.SetClickThrough(bool) error` 签名未变；包导入方仅 `main.go`、`app.go`、`floating.go`（已用全仓库检索核实）。
- `runtime.KeepAlive` 属 Go 标准库 `runtime`；`EnumWindows`、`GetWindowLongPtrW`、`SetWindowLongPtrW`、`SetWindowPos` 均为 `user32.dll` 标准导出函数；`enumWindowsCallback` 变量初始化顺序在 Go 包级变量初始化规则下合法（回调函数不依赖其他包级变量）。

## 2. Bug 检测

- **开放问题数（复审终态）**：P0 0 / P1 0 / P2 0（`issues.json` 中 `issues: []`）。
- **审查过程累计发现并已闭环**：P0 1（模块存量）/ P1 1（初审 diff）/ P2 1（初审 diff），全部在本次优化中修复。

### ❌ 错误（error）——复审已清零

1. **[存量资源泄漏/崩溃] `monster-wails/internal/floating/floating_windows.go:79`（优化前）- P0**（规则：`issue-detector/资源泄漏与内存泄漏 + Go syscall.NewCallback 生命周期`）：每次句柄查找新建闭包并注册回调，Go 运行时按 `*funcval` 指针入全局表且内存永不释放（`cb_max=2000`）；浮窗拖动经 `requestAnimationFrame` 高频触发 `SetWindowPosition`，累计约 2000 次调用即触发 `throw("too many callback functions")` 致命退出。**状态：已修复**（`floating_windows.go:44,89-131` 静态回调 + `lParam` 上下文），不计入纯 diff hunk 初审评分，但纳入模块审查闭环。

### ⚠️ 警告（warning）——复审已清零

1. **[异步/异常吞噬] `monster-wails/internal/floating/floating_windows.go:125`（优化前）- P1**（规则：`backend-standards/第5章禁止吞掉异常 + 调用方重试契约`）：忽略 `SetWindowLongPtrW`/`SetWindowPos` 结果，找到句柄即返回 nil，导致看门狗把 `lastClickThrough` 更新为期望值并停止重试。**状态：已修复**（`floating_windows.go:147-154` 检查 `SetWindowPos` 返回值并回读目标样式位）。

### 💡 建议（info）——复审已清零

1. **[规范与测试边界] `monster-wails/internal/floating/style_test.go:49`（优化前）- P2**（规则：项目规范去魔法值/常量复用/`#region` 归属/函数注释 + 边界覆盖）：局部 `const wsExTransparent` 遮蔽包级常量；穿透测试放在去阴影 `#region` 内，缺干净态关闭穿透与无关位精确断言。**状态：已修复**（`style_test.go:23-28,31-132`）。

## 3. 规范检查

- **状态**：✅ 通过（复审无新增或残留规范问题）。

### backend-standards `review-checklist` 逐项核对（1~28）

- **P0 项（1~7）**：#1 SQL 参数绑定—不涉及；#2 禁止硬编码密钥/Token/敏感 URL—通过（diff 与删除行均无密钥）；#3 事务回滚声明—不涉及；#4 禁止吞异常—初审 #4 类似项已修复（原生失败现返回 `error`），其余未改动代码的忽略项见第 4 节存量观察；#5 日志带异常对象—不涉及 Java 日志框架（Go 返回 `error` 由调用方打印 `err`）；#6 外部输入校验—通过（公开入参为 `bool` 无非法值，`dpi<=0` 有兜底，`lParam==nil` 有守卫）；#7 敏感数据加密/脱敏—不涉及。
- **P1 项（8~21）**：#8 `Message<T>` 封装—不涉及（Go 函数返回 `(T, error)`）；#9 HTTP Method—不涉及；#10 DO/MyBatis 注解—不涉及；#11 Mapper—不涉及；#12 `SELECT *`—不涉及；#13 逻辑删除条件—不涉及；#14 `jdbcType`—不涉及；#15 批量 SQL—不涉及；#16 分页—不涉及；#17 循环内查库—不涉及（循环内仅纯内存枚举回调，无外部 IO/DB）；#18 枚举 `code/desc`—不涉及（Win32 位标志常量非业务枚举）；#19 Controller 分层—不涉及；#20 物理删除—不涉及；#21 禁止直接抛 `RuntimeException`—不涉及（Go 返回标准 `errors.New`，无 panic 抛出）。
- **P2 项（22~28）**：#22 命名—通过（遵循项目 Go 小驼峰/大驼峰惯例，优先于 Java 全大写常量规则）；#23 格式—通过（`gofmt` 通过，Tab 缩进为 Go 标准，覆盖 Java 4 空格兜底规则）；#24 未使用导入/通配符导入—通过（`runtime` 已使用，无通配符导入）；#25 字段注释—通过（新增结构体字段与常量均有中文注释，测试函数均补中文注释）；#26 函数长度/嵌套/魔法值—通过（新增函数均 ≤35 行、嵌套 ≤2 层，测试样式位均为命名常量）；#27 删除注释掉的死代码—通过（无注释掉的旧代码）；#28 避免过度封装（YAGNI）—通过（未抽多余接口或辅助类，仅 1 个 1 行纯校验函数供跨平台测试复用）。

### 工具执行状态（复审）

| 工具 | 状态 | 结果摘要 / 原因 |
| --- | --- | --- |
| `gofmt` | `passed` | `gofmt -l monster-wails/internal/floating` 无输出，退出码 0 |
| `go vet`（darwin） | `passed` | `go vet ./internal/floating/...` 退出码 0 |
| `go vet`（windows） | `passed` | `GOOS=windows GOARCH=amd64 go vet ./internal/floating/...` 与 `go vet .` 退出码均为 0（含 `unsafeptr`） |
| `go test`（darwin） | `passed` | `go test ./internal/floating/... -v` 全部通过（含 AppKit 真实窗口集成测试、5 组穿透样式用例、3 组回读校验用例） |
| `go test -c`（windows 交叉编译） | `passed` | `GOOS=windows GOARCH=amd64 go test -c` 编译通过，退出码 0 |
| `tsc` | `skipped` | 本次送审文件全部为 Go，无 TS/TSX 变更，针对 diff 不适用（发版阶段另行全量执行） |
| `knip` | `skipped` | 本次送审文件全部为 Go，JS/TS 死代码扫描针对 diff 不适用 |
| `eslint` | `skipped` | 本次送审文件全部为 Go，针对 diff 不适用（发版阶段另行全量执行） |

## 4. 专项扫描（触发式）

### 4.1 影响范围分析（impact-analyzer）

| 改动点 | 类型 | 受影响方 | 影响方式与真实影响级别 |
| --- | --- | --- | --- |
| `floating.SetClickThrough` 实现与错误返回严格化 | 导出函数（签名不变） | `floating.go:209,256`、`app.go:1209` | 接口兼容，无需同步改代码；失败时更可能返回 `error`（触发已有重试/报错分支），Windows 浮窗穿透行为变化——**影响：中** |
| `findFloatingWindowHandle` 改为静态回调 + `lParam` | 包内私有函数 | `floating_windows.go` 内 `SetClickThrough`、`applyFloatingWindowStyles`、`GetWindowPosition`、`SetWindowPosition`、`CenterWindow` | 签名不变、查找筛选条件逐行等价；消除回调槽位泄漏并降低每次枚举开销——**影响：中**（内部行为路径，外部兼容） |
| `style.go` 新增 `clickThroughStyleMask` / `clickThroughStyleApplied`，调整 `clickThroughExStyle` 局部变量名 | 未导出纯函数/常量 | 仅 `floating` 包与 `style_test.go` | 无外部引用方，纯内部实现——**影响：低** |
| `style_test.go` 测试重组 | 测试代码 | 无生产引用方 | 仅测试可读性与覆盖度——**影响：低** |
| 前端桥接 `settingsBridge.ts` / `useFloatingDrag.ts` | 下游调用链（未改文件） | 浮窗拖动与位置恢复 | `SetWindowPosition` 签名与行为不变，仅底层句柄查找更稳定——**无需同步修改** |

- **全局公共面结论**：无前端全局组件、路由、store、请求封装、全局样式或依赖配置改动，**无前端全局影响**；Windows 浮窗原生穿透与句柄查找为模块内行为改进。
- **敏感信息检查**：扫描全部新增/删除行，未发现密钥、Token、密码、内网地址等敏感信息。

### 4.2 其他专项

- **前端设计规范**：不涉及（未修改任何 React/Ant Design 组件、样式文件或设计 token；原生 Win32 扩展样式位不按前端 UI 设计规范审查）。
- **性能 / SQL**：SQL 不涉及；性能未触发扣分场景，且有正向收益（`findFloatingWindowHandle` 去掉每次闭包堆分配与 `NewCallback` 全局锁/哈希表注册查找，高频拖动受益）。
- **需求一致性**：无独立 PRD 链接。按用户指令「代码有改动，看一下，对每个模块进行代码审查，优化后重新发版」与代码注释目标核对：✅ 一致（实现只切穿透位、清残留分层位、保留 `WS_EX_NOREDIRECTIONBITMAP`，并补齐审查发现的稳定性与错误闭环问题）。

### 4.3 存量观察（本次按「精准改动」原则未改，供后续排期）

- `ConfigureWindow`（`floating_windows.go:159-165`）首次失败后只做一次 300ms 延迟重试并忽略重试错误；`main.go:187` 在 `OnDomReady` 会再次调用 `ConfigureWindow()`，已有二次兜底，风险较低。
- `CenterWindow`（`floating_windows.go`）未检查 `GetWindowRect`/`SetWindowPos` 返回值（改动前既有），本次未触碰该函数逻辑，建议后续单独收口原生定位错误处理。

### 4.4 回归建议（Windows 实机）

1. 开启/关闭浮窗「鼠标穿透」多次切换，确认开启时鼠标点击确实落到下层窗口、关闭时浮窗恢复可交互。
2. 在穿透开启、关闭两种状态下，用外部窗口采集（OBS / WGC `CreateForWindow`）采集浮窗，确认不再报 `0x80070057` 且透明文字画面正常。
3. 累计长时间、多轮拖动浮窗（超过 2000 次位置更新）并重启浮窗，确认不崩溃且位置记忆正常。
4. 从 `1.7.1` 通过 Gitee Release 自动升级到 `1.7.2`，确认更新弹窗日志、安装包替换与重启版本号正常。

## 5. 未执行检查项声明

- **diff 审查与适用工具检查**：无（`local` 模式、`truncated=false` 全量送审，适用 Go 工具全部执行成功，`tsc/knip/eslint` 对纯 Go diff 不适用已如实记 `skipped`）。
- **运行态环境限制说明（非审查漏项，单独声明）**：当前执行环境为 macOS，Windows 实机的物理鼠标穿透命中测试、外部采集器 WGC `CreateForWindow` 效果与 Windows 真机连续拖动稳定性**无法在本机运行验证**。本次这些项仅验证到「纯函数与 macOS 集成测试通过 + Windows `go vet` / 测试交叉编译通过」中间层，后续再叠加发版三端构建、包内版本与 SHA256、远端附件下载一致性校验。

## 6. 总体评估

- **当前开放问题**：P0 0 个 / P1 0 个 / P2 0 个。
- **过程问题闭环**：累计发现 P0 1 个（存量回调槽位泄漏）、P1 1 个（穿透写入吞错）、P2 1 个（测试规范与边界），均已修复并有对应测试或静态/交叉编译验证；无 P0 豁免项。
- **初审综合结论**：修复后可交付（初审 diff 总分 86.19，因存在 1 个 P1 按门禁判为「修复后可交付」）。
- **复审综合结论**：**可交付**（代码审查维度：总分「优」、无开放 P0/P1/P2、覆盖完整）。
- **交付边界提醒**：上述「可交付」指代码审查与已执行自动检查结论；Windows 实机鼠标穿透、WGC 采集终态需在 Windows 机器按第 4.4 节做运行验收，本报告不将其表述为已在真机验证通过。

## 7. 🏆 改动质量评分（diff-scorer）

### 评分表

| 维度 | 权重 | 得分(0~4) | 加权 | 说明（含文件/行号或 hunk 引用） |
| --- | --- | --- | --- | --- |
| 正确性 | 30% | 4 | 4/4×30 = 30.00 | 无问题命中（无 P0/P1/P2）。`style.go:53-66` 纯函数与校验逻辑被 `style_test.go:46-132` 表驱动用例精确验证；`floating_windows.go:89-156` 静态回调、句柄筛选与错误分支逻辑自洽，Windows 交叉编译/vet 通过。 |
| 代码合理度 | 20% | 4 | 4/4×20 = 20.00 | 无问题命中。复用既有 `toToolWindowExStyle` 与纯函数分层，跨平台可测；用 Win32 原生 `lParam` 传上下文替代闭包共享状态或全局锁，抽象恰当不过度设计（`floating_windows.go:74-131`、`style.go:50-66`）。 |
| 健壮性 | 20% | 4 | 4/4×20 = 20.00 | 无问题命中。`floating_windows.go:90-92` 空 `lParam` 守卫、`:123` `runtime.KeepAlive` 保活、`:147-154` `SetWindowPos` 返回值检查与穿透/分层位回读校验完整覆盖原生失败路径；原有 `dpi<=0` 兜底保留。 |
| 代码冗余度 | 15% | 4 | 4/4×15 = 15.00 | 无问题命中。消除每次新建闭包回调的重复开销与测试局部常量重复硬编码（`style_test.go:23-28` 统一复用包级常量），无死代码、无未使用声明。 |
| 可读性 | 15% | 4 | 4/4×15 = 15.00 | 无问题命中。命名语义化（`nextExStyle`、`searchContext`、`testCase`），新增类型/函数/常量/测试函数均有中文注释，`#region` 归属清晰（`style_test.go:5-161`），`gofmt` 格式统一。 |
| 性能（触发式） | 专项扣分 | -0 | -0 | 不扣分。虽触及句柄枚举性能点，但属正向优化（去除每次回调注册/哈希查表），无循环查询或重复大对象创建问题。 |
| 安全性（触发式） | 专项扣分 | -0 | -0 | 不涉及。无注入、XSS、硬编码密钥或越权面；`unsafe.Pointer` 使用经 `go vet`（含 `unsafeptr`）验证。 |

### 逐 hunk 评分依据（9 个 hunk，权重按改动行数）

| hunk | 文件与位置 | 改动行数权重 | 五维得分（正确性/合理度/健壮性/冗余度/可读性） |
| --- | --- | --- | --- |
| 1 | `floating_windows.go` `@@ -5,6 +5,7 @@`（引入 `runtime`） | 1 | 4 / 4 / 4 / 4 / 4 |
| 2 | `floating_windows.go` `@@ -13,10 +14,6 @@`（移除 Win32 本地常量重复定义） | 4 | 4 / 4 / 4 / 4 / 4 |
| 3 | `floating_windows.go` `@@ -41,8 +38,10 @@`（注册包级唯一 `enumWindowsCallback`） | 6 | 4 / 4 / 4 / 4 / 4 |
| 4 | `floating_windows.go` `@@ -72,65 +71,87 @@`（`windowSearchContext`、静态回调、`SetClickThrough` 校验闭环） | 104 | 4 / 4 / 4 / 4 / 4 |
| 5 | `style.go` `@@ -27,6 +27,12 @@`（`wsExTransparent`/`wsExLayered`/`clickThroughStyleMask` 常量） | 6 | 4 / 4 / 4 / 4 / 4 |
| 6 | `style.go` `@@ -41,6 +47,24 @@`（`clickThroughExStyle` 与 `clickThroughStyleApplied`） | 18 | 4 / 4 / 4 / 4 / 4 |
| 7 | `style_test.go` `@@ -4,6 +4,7 @@`（测试首函数补中文注释） | 1 | 4 / 4 / 4 / 4 / 4 |
| 8 | `style_test.go` `@@ -17,10 +18,17 @@`（测试常量去遮蔽与 region 调整） | 11 | 4 / 4 / 4 / 4 / 4 |
| 9 | `style_test.go` `@@ -34,6 +42,100 @@`（表驱动穿透与回读测试） | 94 | 4 / 4 / 4 / 4 / 4 |

### 总分：100/100（等级：优）

- **评分覆盖度**：完整（`local` 全量 diff，`truncated=false`；各固定维度按改动行数加权均为 4.0000 分，加权贡献合计 30+20+20+15+15 = 100，专项扣分 0）。
- **阻断项**：无（所有固定维度均 4 分，远大于 1 分阈值）。
- **评分依据摘要**：复审上游 `issues.json` 开放问题共 0 条（P0 0 / P1 0 / P2 0），覆盖 9 个 hunk（合计 245 改动行）；初审评分 86.19/100（优，但带 P1 判修复后可交付），本次修复闭环后提升为 100/100（优）。
