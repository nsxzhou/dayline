# 实施计划

> 从零代码到 M1 的顺序、门槛与验收。产品范围见 [PRD](./PRD.md)，分层见 [architecture](./architecture.md)，工程纪律见 [conventions](./conventions.md)。本文件回答"先做什么、做到什么算过"；里程碑的用途见 [roadmap](./roadmap.md)。

## 0. 起点（2026-11-26 核实）

| 项 | 事实 | 影响 |
|---|---|---|
| 代码 | 无 `go.mod`、无 `internal/`、无 `cmd/` | 从脚手架开始 |
| 版本控制 | 目录不是 git 仓库 | 先建基线再动手 |
| Go | 本机 1.27.0；MyGo v0.10.0 的 `go.mod` 要求 1.27.3；Homebrew 有 1.27.4 | 先升级 |
| mygo CLI | 未安装；官方模板把 CLI 作为 tool 依赖，用 `go tool mygo dev` | 不做全局安装，按项目钉 v0.10.0 |
| MyGo | 最新 tag v0.10.0（2026-11-17），main 仍在推进 | 钉 v0.10.0，按周跟 release |
| SQLite | `sqlite.Open` 直接可用；桌面端预编译，无需 Zig、无 cgo | R6 的 Zig 疑点基本解除，S0 实测确认 |
| SQLite 事务 | `DB.Transaction(ctx, []Statement)`：`BEGIN IMMEDIATE`、批内不可读、失败整体回滚 | 见 §2.0 的文档更正 |
| 自绘 | v0.10.0 有 `Theme`、`canvas`、`svg`、系统字体栈 | S0 画一次确认 |

## 1. S0 · 能力验证竖线（1–2 天）

目标一句话：**窗口、库、一条记录、一次自绘，四件事在同一天内打通且互不阻塞。**

这不是 M0 的压缩版，而是一次性的验证；代码不进 `internal/`，验证完就删，结论留在文档里。

### S0.1 工具链

```sh
brew upgrade go                                   # → 1.27.4
git init && git add -A && git commit -m "docs: baseline"   # 文档与设计稿入库
```

脚手架不要直接铺进仓库（仓库根已有文档）：先 `mygo init --template native` 到临时目录，读懂它生成的 `go.mod`、tool 依赖、窗口入口与 mygo 配置文件，再把需要的部分手工搬进 `cmd/dayline`。

```sh
mygo init --template native /tmp/dayline-scaffold
```

验收：`go tool mygo dev` 能起一个 native 窗口；ad-hoc 签名可用（无开发者证书）。

### S0.2 SQLite 门槛（30 分钟，硬性）

用临时库依次验证，任一项失败即判定"插件不适合"，切 `modernc.org/sqlite` 并补 ADR-0008：

1. `sqlite.Open` 打开临时文件库。
2. `PRAGMA journal_mode=WAL` 能设置并读回 `wal`。
3. `PRAGMA foreign_keys` 为开；`PRAGMA synchronous` 可设为 `NORMAL`。
4. `Transaction` 写两条、其中一条故意失败 → 读回确认整体回滚。
5. `Transaction` 内写 `PRAGMA user_version` → 提交后读回。
6. 附件场景需要的 `INSERT ... SELECT` 能在批内执行。

**门槛是时间，不是完美**：30 分钟内无法走完就换驱动。`store` 层只暴露值类型与接口，换驱动不应穿透这一层。

### S0.3 自绘门槛

在一个窗口里画：v2 纸色背景、1px 脊线、44px 朱红印章（含 3px 内缩骨白细框）、一行 16px 中文正文与 11px SF Mono 时间。浅色与深色各一份。

判据只有一条：**能不能画**。不要求像素级还原设计稿——那是 M1 的事。

### S0.4 写入闭环

附件先写盘并 `fsync` → 单事务写 `entries` + `tags` + `entry_tags` + `attachments` → 查询读回 → 在窗口里渲染这一行。

顺带验证一次失败路径：事务失败后库里没有记录、草稿保留、落盘的附件成为孤儿（这是预期结果，不做清理）。

### 退出条件

- `go tool mygo dev` 起的窗口里，能看到一条从 SQLite 读出来的记录，带脊线与印章。
- R6 的三项（Go 版本、Zig、ad-hoc 签名）都有明确结论，回写 [risks.md](./risks.md#待验证项)。
- 若保留插件：补 ADR-0008，记录"语句批事务模型"及其代价。

### S0 结果（2026-11-26，已完成）

| 项 | 结论 |
|---|---|
| 工具链 | `brew upgrade go` → 1.27.4；`mygo init --template native` 生成 `go 1.27.4` 与 `tool github.com/egoist/mygo/cmd/mygo`；仓库 `go.mod` 仍写 1.27.3 |
| 配置 | `mygo.json` 的 `main` 指向 `./cmd/dayline`；`out` 为 `build`；标识为 `com.zhouzirui.dayline` |
| 窗口 | `go tool mygo dev` 起窗口，ad-hoc 签名可用（无开发者证书） |
| SQLite | 六项门槛全过，约 6 秒；**不需要本地 Zig 或 cgo** |
| 自绘 | 纸底、1px/2px 脊线、44px 印章（含内框）、现在刻度、宋体与等宽时间都能画；`ui.NewTester.Image()` 可无窗口出图，浅深各一张 |
| 写入闭环 | 附件写盘 + `fsync` + 目录 `fsync` → 单语句批写 entries/tags/entry_tags/attachments → 读回渲染；重复 seed 不产生第二条 |
| 偏差 | `.oil-ui/.gitignore` 原本是 `*`，会把设计稿挡在版本库外；已改为只挡 `.DS_Store` |

保留插件的决定记录在 [ADR-0008](./adr/0008-statement-batch-transactions.md)。

自绘证据（`ui.NewTester` 无窗口渲染，非设计稿）：[浅色](./assets/s0-render-light.png) · [深色](./assets/s0-render-dark.png)。

### 产物去留

原计划把验证代码放在 `spike/` 顶点目录并走 `spike/toolchain` 分支；实际没开分支：代码在 `586304f` 提交一次作为证据，随后在 `85468fc` 删除，结论留在本文与 ADR-0008。比留一个不再维护的目录干净。

## 2. M0 · 骨架

**已完成 2026-11-26。** `model` / `store` / `library` / `app` / `view` 与 `cmd/dayline` 全部到位；单实例、启动顺序、启动错误对话框都跑通，删库重启能自动重建。视图渲染证据：[浅色](./assets/m0-view-light.png) · [深色](./assets/m0-view-dark.png)。

### 2.0 一处文档更正：SQLite 的事务模型

`conventions.md` 原写的 `Up func(ctx context.Context, tx *sqlite.Tx) error` 在 MyGo v0.10.0 中不存在。实际能力：

| API | 语义 |
|---|---|
| `sqlite.Open(ctx, path, opts) (*DB, error)` | 打开连接；`DB` 可跨 goroutine，操作串行 |
| `DB.Execute(ctx, sql, args...)` | 恰好一条语句；拒绝事务控制、`ATTACH`、`VACUUM INTO` |
| `DB.Query(ctx, sql, args...)` | 返回 `Columns` 与 `Values [][]any`，一次取完 |
| `DB.Transaction(ctx, []Statement)` | `BEGIN IMMEDIATE`，批内不可读，任一失败整体回滚，只返回 `Result` |

由此推出三条落地规则：

1. **迁移是语句列表，不是函数。** 迁移本来就不许读业务数据，静态 `[]Statement` 足够；`user_version` 由框架在同一批次末尾写入。
2. **事务内不做"先查 id 再插"。** 标签关联用 SQL 解析：
   ```sql
   INSERT INTO tags (key, name, created_at) VALUES (?, ?, ?) ON CONFLICT(key) DO NOTHING;
   INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?;
   ```
   Entry 与 Attachment 的 id 全部在 Go 侧生成（UUIDv7），不依赖 `LastInsertID`。
3. **查询一次取完全部行。** 时间线必须 `LIMIT` 分页；导出按年分批读，不要把整库一次装进内存。

### 2.1 任务顺序

每项都要能独立验收，做完一项提交一次。

| # | 内容 | 验收 | 状态 |
|---|---|---|---|
| 1 | `internal/model`：Entry / Tag / Attachment / Draft、Day 推导、标签归一化（NFKC → 小写 → 去空白 → `/` 归并）、UUIDv7（`internal/id`） | 单测覆盖不变量、跨午夜、跨时区、`Work` 与 `work` 同键 | ✅ 2026-11-26 |
| 2 | `internal/store`：打开并断言 PRAGMA、迁移框架、迁移 1（完整 schema）、CRUD、按天查询 | 集成测试用临时库；删库重建、迁移失败不启动、事务回滚 | ✅ 2026-11-26 |
| 3 | `internal/library`：库目录解析、附件暂存（写 + fsync + 相对路径）、`.cache/thumbs/` 缩略图 | 暂存在事务之前完成；移动库目录后路径仍有效 | ✅ 2026-11-26 |
| 4 | `internal/app`：Capture / Edit / Copy / Delete / Restore / Draft / Export 用例；异步边界 | 失败时事务回滚、草稿保留、错误可读 | ✅ 2026-11-26 |
| 5 | `internal/view`：v2 主题 token + 最小时间线（日期头 + 一条记录 + 脊线 + 印章） | `ui.NewTester` 在无窗口环境通过 | ✅ 2026-11-26 |
| 6 | `cmd/dayline`：单实例、启动顺序（配置 → 开库 → 迁移 → 草稿 → 时间线 → 窗口）、库位置、启动错误对话框 | 关掉重开，库在预期位置；迁移失败不进界面 | ✅ 2026-11-26 |
| 7 | 导出：整库 Markdown + 附件副本（无界面入口，留到 M1） | 连续导出两次逐字节一致（除 `exported_at`） | ✅ 2026-11-26 |

计划外的两个包：`internal/id`（UUIDv7 叶子包）与 `internal/config`（设置文件读写），都只依赖外部库或标准库。M0 结束时 `go test ./...` 共 8 个包、视图测试 5 个；`go test -race ./internal/...` 通过。

### 退出条件

- 删除数据库文件后重启，能自动重建 schema。✅ 真机验证
- 视图测试在无窗口环境下通过。✅
- 关掉 app 再打开，数据库文件仍在预期位置。✅

**M0 真机记录（2026-11-26）**：首次启动在 `~/Documents/Dayline` 建库（WAL，`user_version = 1`）；删掉 db 与 `-wal/-shm` 后重启自动重建；第二次启动立即退出（`exit=0`）并由第一个实例接管；设置写在 `~/Library/Application Support/Dayline Dev/config.json`。界面目前只有只读时间线，草稿只加载不写入。

## 3. M1 · 能用（下一步，尚未开始）

### 3.1 范围

**做**：虚拟化时间线（按天分组、吸顶日期头、倒序）、速记写作行（多行 Markdown 源、标签补全、拖入附件、⌘↩）、Markdown 渲染（含任务勾选）、图片内联与预览、文件卡片与系统打开、编辑（Markdown 源）、复制、软删除、回收站、删除撤销条与 ⌘Z、悬停 `···` 操作、搜索（关键词 + 标签组合）、草稿恢复、整库导出、设置（库位置、时间格式、语言、上次导出）、错误与降级状态。

**不做**（已在路线图中排到 M2/M3）：月历跳转与 ⌘K、搜索命中高亮、结构化编辑（任务逐行 / 图片说明 / 引文出处）、标签管理界面、动效与悬停精修、边缘书签与面板、音频。

**M0 遗留，M1 一并收**：

- 视图文案暂时集中在 `internal/view/text.go` 的 zh/en 两张表里，要迁到 MyGo 的 locales 目录；语言也应跟随系统而不是写死中文。
- 窗口现在用系统标题栏；`hiddenInset` 与 44px 顶栏要和速记写作行一起做。
- 时间线只加载首屏 100 条，分页与真实滚动加载尚未接。
- 第二实例目前只聚焦主窗口，M3 改成唤起边缘面板。

### 3.2 视觉

M1 **落地 v2 的几何与主题 token**，因为脊线决定内容列的 x 坐标，后补等于重排：

- 主题：暖纸 / 墨 / 弱化 / 边线 / 朱红 / 危险，浅深两套，全部从 `Context.SetTheme` 派生；不在控件里硬编码色值。
- 自绘三件套：日期印章、脊线（今天 2px 朱红 / 过去 1px 灰）、"现在"刻度。
- 布局：760×820，内容列 680，时间槽 48，脊线 x=56，正文 x=88 宽 520；窄窗按 [ui-design.md](./ui-design.md) §12。
- 字体分工：日期数字衬线、正文系统无衬线 16px、时间与标签 SF Mono 11px。

**不做**：过渡动效、悬停微交互、Reduce Motion 的完整适配——这些属于 M2 的精修，但状态本身（悬停、选中、展开）在 M1 就要正确。

### 3.3 交互细节

- 编辑按 [ui-design.md](./ui-design.md) §5.3：就地编辑 Markdown 源，标签与附件保留。
- 删除后出现 5 秒撤销条，⌘Z 触发同一动作；回收站是它的兜底，不是替代。
- 悬停行右侧出现 `···`，作为编辑 / 复制 / 删除的鼠标入口；键盘与右键菜单同时可用。
- 今年内的日期显示"今天 / 昨天 / 月日"，跨年显示年份；时间格式跟随设置。

### 退出条件

> 连续一周用它替代 Obsidian 插件记录日常，期间没有产生"还是回去用插件吧"的念头。

## 4. 测试与验收

| 层 | 内容 | 命令 |
|---|---|---|
| 单元 | `model` 的不变量、时间推导、标签归一化 | `go test ./internal/model/...` |
| 集成 | 每个迁移、每个查询、事务回滚、附件暂存 | `go test ./internal/store/... ./internal/library/...` |
| 视图 | 空态、列表、回收站、错误、输入与提交、IME 组合 | `go test ./internal/view/...` |

- **golden 截图只给自绘三件套**（印章、脊线、现在刻度），浅深两态；其余界面只做行为断言，避免字体与系统版本造成的误报。
- **性能基准是手动的**：用 `devtools/seed` 生成 1 万条（跨年、多附件、长正文），验收滚动无可感知卡顿、搜索 < 100ms。不进测试套件。
- **CI 暂不建立**：没有远程仓库。本地提交前跑 `go test ./...` 与 `go vet ./...`。
- 每次 MyGo 升级按 [conventions](./conventions.md#框架升级流程) 走，视图测试是唯一回归网。

## 5. 本轮确定的约定

| # | 决定 |
|---|---|
| 1 | S0 能力验证先行，再进 M0 |
| 2 | `git init` 后一次性基线提交，文档与设计稿全部入库 |
| 3 | 升级到 Go 1.27.4；`go.mod` 写 1.27.3 |
| 4 | MyGo 钉 v0.10.0，按周跟 release，不跟 main |
| 5 | SQLite 先试插件（30 分钟门槛），不通过切 `modernc.org/sqlite` 并补 ADR-0008 |
| 6 | v2 几何与主题进 M1；动效、月历、结构化编辑、边缘面板留 M2/M3 |
| 7 | 月历跳转留 M2；撤销条进 M1；悬停 `···` 进 M1；搜索高亮留 M2 |
| 8 | 编辑在 M1 按 §5.3 的 Markdown 源；结构化编辑 M2 再评估 |
| 9 | 测试先做行为断言，golden 只覆盖自绘三件套 |
| 10 | 允许小而稳的依赖（UUIDv7 用 `google/uuid`）；其余能用标准库就不引 |
| 11 | 标识符与提交信息英文，注释中文只写"为什么"，文档中文 |

## 6. 第一次动手（已于 2026-11-26 执行）

按顺序执行，每步都应当能单独撤回。以下是当时执行的命令，留作下次搭环境的参照：

```sh
brew upgrade go                                  # 1.27.4
go version                                       # 确认 ≥ 1.27.3

git init
# 写入 .gitignore：/build、/dist、*.app、.DS_Store、spike/
git add -A && git commit -m "docs: baseline before M0"

mygo init --template native /tmp/dayline-scaffold   # 读，不搬
# 手工建立 go.mod（module github.com/zhouzirui/dayline, go 1.27.3）
#   与 tool 依赖 github.com/egoist/mygo/cmd/mygo@v0.10.0
go tool mygo dev                                 # S0.1 验收：窗口能起
```

之后进入 S0.2，30 分钟计时开始。
