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

## 3. M1 · 能用（S1–S10 已完成，等待一周日常验收）

### 3.1 切片顺序（2026-11-26 定）

M1 不按交付物平铺，按**可独立验收的竖切片**推进：每片做完提交一次，前一片不依赖后一片。S4 之后开始日常使用，正式的一周验收仍放在 M1 末尾。

**进度：S1 ✅、S2 ✅、S3 ✅、S4 ✅、S5 ✅、S6 ✅、S7 ✅、S8 ✅、S9 ✅、S10 ✅（2026-11-26）；M1 代码完成，正式退出条件仍是一周日常使用。**

| # | 切片 | 内容 | 验收 |
|---|---|---|---|
| S1 | 速记（正文） | 「现在」刻度；Composer 收起/展开（多行 Markdown 源、IME、`⌘N` / `⌘↩` / `Esc`）；提交后清空并回到今天顶部；草稿 500ms 落盘与重启恢复；内联错误 + 重试 | 真机与视图测试覆盖收起、展开、有草稿、提交中、失败；强退重启草稿仍在；新条目出现在今天顶部 |
| S2 | Markdown 渲染 | 用 `ui/markdown.View` 替换纯文本；GFM 标题/列表/任务/表格/代码/引用/链接；任务勾选回写正文；长正文 6 行折叠；链接交系统浏览器 | 各语法与折叠有视图测试；勾选任务后库里的 `body` 与 `updated_at` 更新 |
| S3 | 编辑 / 复制 / 删除 + 撤销 | 悬停 `···`、键盘选中、右键菜单；就地编辑正文（标签与附件在 S5/S6 接进同一个编辑器）；软删除；5 秒撤销条与 `⌘Z`；复制 | 编辑不改 `created_at` 与 `day`；撤销恢复原位；复制生成新 Entry |
| S4 | 分页 | 游标从「天」改为 `(day, created_at, id)` 键集；`ListState.EndReached` 滚动加载；顶部插入保持视口 | seed 1 万条滚动无卡顿；同一天超过一页不漏行 |
| — | **检查点** | 从这里开始每天用，不等 M1 全完 | 使用中暴露的问题回写本表与 ui-design |
| S5 | 标签 | Composer 标签行（独立字段，不从正文解析 `#`）、补全、条目内展示与层级名 | 标签归一化与展示名正确；补全键盘可达；大小写同键 |
| S6 | 附件 | 回形针与拖入、附件托盘、缩略图、内联图片、文件行、预览层、缺失与解码失败态 | 暂存先于事务；大图不阻塞列表；HEIC 策略在开工前定（见下） |
| S7 | 顶栏 + 搜索 + 标签筛选 | `hiddenInset` 44px 顶栏；`SearchField` + 150ms 防抖；结果计数；单标签筛选（可与搜索组合）；文案迁到 locales 并跟随系统语言 | 中文子串可搜；IME 组合期间不触发；语言切换即时生效 |
| S8 | 回收站 | 视图切换、按删除日分组、恢复、彻底删除、30 天可清理 | 恢复回原日期；彻底删除只删行、不删文件 |
| S9 | 导出 + 设置 | 设置窗口（通用 / 库 / 导出 / 关于）；更改库位置；导出入口与进度 | 连续导出两次逐字节一致（除 `exported_at`）；换库三种结果都正确 |
| S10 | 收尾 | 时间格式 12/24；错误态清单逐项核对；视图测试清单收口；1 万条性能基准手跑一次 | 清单里每一状态都有对应测试；没有「暂时这样」的残留 |

与 M0 遗留项的对应：

- 文案已迁到 `locales/zh-Hans.json` 与 `locales/en.json`，`go tool mygo generate` 生成 `locales/catalog_gen.go`；`view.textFor` 只做查表，界面跟随系统语言（S7 完成）。
- 顶栏与 `hiddenInset` 已在 S7 接上；Composer 不依赖顶栏。
- 分页在 S4 接上；S1–S3 继续用首屏 100 条。
- 第二实例的「唤起边缘面板」仍留 M3，不在 M1 改。
- HEIC：Go 标准库不能解码，**已决定降级成文件卡片**（S6，2026-11-26）。HEIC/HEIF、TIFF、AVIF、SVG 等不可解码的 `image/*` 在落盘时记为 `kind = file`，条目里显示文件行，仍可用系统默认 app 打开；不引入 cgo 解码器。损坏的 PNG/JPEG 仍显示「无法显示这张图片」占位。

三条已核实的实现约束（MyGo v0.10.0）：

- Composer 可以作为虚拟列表的一行，焦点与编辑状态随 `ListState.Key` 走；不需要固定在列表上方。S1 提交后用 `ScrollTo` 回顶部；列表默认的锚点行为（`KeepOffset=false`）会在顶部插入时保持当前视口，正好用于 S4。
- 日期与数字格式用公开的 `i18n.FormatDate` / `FormatNumber`，传 `Context.Locale()`；`Context` 本身没有格式化方法，也不手工拼接。日期头已在 S7 接入。
- 异步用例的结果回主线程用 `mygo.RunOnMain`（公开 API；主线程直调，跨线程时等回调返回）；`app.Options.Post` 在 `cmd/dayline` 里接它。

#### S1 结果（2026-11-26）

- 内容：今天的日期头、现在刻度、Composer 收起/展开（IME、`⌘N` / `⌘↩` / `Esc`）、提交后回到今天顶部、500ms 草稿与重启恢复、失败内联错误与重试。提交期间继续写字时，新内容不会被提交成功清掉。
- 视图测试新增 12 个用例：收起、点击展开、`⌘N` 聚焦、提交、失败保留草稿、提交中禁用、草稿防抖、草稿恢复、`Esc`、IME 组合、空正文禁用、窄窗；另覆盖错误文案映射。`go test ./...` 与 `go test -race ./internal/...` 通过。
- 真机：`go tool mygo dev` 构建并启动正常；交互行为由 `ui.NewTester` 覆盖，手动输入留给日常试用。
- 证据：[收起 · 浅色](./assets/s1-composer-collapsed-light.png) · [展开 · 浅色](./assets/s1-composer-expanded-light.png) · [展开 · 深色](./assets/s1-composer-expanded-dark.png) · [展开 · 窄窗](./assets/s1-composer-narrow.png)。
- 与设计的偏差：宽窄分界按 **680px**（设计写 560，但宽档正文列需要 88+520+72=680 才不溢出）；窄窗收起态按 §12 隐藏 `⌘↩` 提示；收起态的「草稿」标记放在行右端；焦点环由 `⌘N` 与键盘焦点触发，鼠标点击只显示光标；MyGo 没有公开的 blur，提交成功收起后输入焦点仍留在速记行（再输入会展开）。
- 草稿写入与提交清空在 `app` 里串行并用代次淘汰旧请求，避免快速输入后提交时旧草稿被写回。

#### S2 结果（2026-11-26）

- 正文改用 `ui/markdown.View`（CommonMark + GFM）：标题、列表、任务、表格、代码、引用、链接；任务勾选经 `app.ToggleTask` 回写正文与 `updated_at`（新增 `store.UpdateBody`，标签与附件不动）；链接用框架默认行为交给系统浏览器；长正文按完整布局高度折到 6 行，`展开 / 收起` 只在本次会话记忆。
- 测试：Markdown 语法渲染、任务复选框与行号、勾选后正文、链接打开、折叠/展开；`app.ToggleTask` 覆盖标签保留、`updated_at`、非任务行、越界行与大写 `[X]`。`go test ./...`、`go vet ./...`、`go test -race ./internal/...` 通过。
- 证据：[渲染 · 浅色](./assets/s2-markdown-light.png) · [展开 · 浅色](./assets/s2-markdown-expanded.png) · [渲染 · 深色](./assets/s2-markdown-dark.png)。
- 与设计的偏差：
  - 勾选框沿用 markdown 主题的「实心框 + 白勾」，把填充色定为中性深灰以避免红色；设计的「无填充 + `TextMuted` 勾」需要自定义任务块，留到 M2 评估。
  - 正文内文本选择保持关闭：`Options.ShareSelection` 在没有外层 Selectable 时不给选择，与设计 §5.3 一致。
  - 代码块带框架自带的语言标签与 Copy 按钮。
  - 折叠按 6×27.2px 像素裁切，带头部等不同行高的结构化正文可能在裁切线上出现半行；完整 Markdown 仍会为测量布局一次。4200 字正文的帧耗时已在 S10 实测（首布局后约 0.7ms）。
  - 链接使用主题 Accent 色（朱红），不是下划线；设计没有规定链接样式。

#### S3 结果（2026-11-26）

- 行交互：悬停/选中时右侧出现 `···`，菜单与右键菜单共用「编辑 / 复制 / 删除」；点击选中，`Tab` 从速记行进入列表后 `↑/↓` 移动，`Enter` 编辑，`Space` 展开/收起长正文，`Delete` / `Backspace` 移到回收站，`⌘Z` 撤销最近一次删除，`Esc` 按「编辑 > 速记 > 选中」逐层退出。
- 编辑：就地纸面带 + Markdown 源，`⌘↩` 保存、`Esc` 取消，失败内联错误并保留编辑态；正文为空且无附件时禁用保存。标签与附件原样保留，编辑它们要等 S5/S6 接进同一个编辑器。
- 复制：新 Entry 取当下时间，插到顶部并高亮 1.2 秒。
- 删除：软删除，底部 Toast 5 秒「已移到回收站 · 撤销」；多次删除只保留最近一次；恢复按时间插回原位。
- 测试：新增 12 个视图测试（菜单编辑保存、右键删除撤销、`⌘Z`、复制、键盘选中、悬停出 `···`、`Space` 折叠、`Esc` 取消、保存失败、撤销过期、速记 `Tab` 进列表、点击速记行不选中）与 `DeleteAsync` / `RestoreAsync` 的应用测试。`go test ./...`、`go vet ./...`、`go test -race ./internal/...` 通过。
- 证据：[选中 · 浅色](./assets/s3-selection-light.png) · [悬停](./assets/s3-hover-light.png) · [编辑](./assets/s3-editor-light.png) · [选中 · 深色](./assets/s3-selection-dark.png)。
- 与设计的偏差：
  - 撤销条用框架 Toast（窗口底部、5 秒、带「撤销」），不是 v2 的纸面 chip；Toast 不在 `ui.Tester.Image()` 的截图里，行为由文本与回调测试覆盖，样式留 M2。
  - 选中行在列表有焦点时总画 2px `Focus` 环（鼠标点击选中也会出现），不只是键盘选中。
  - `···` 在悬停的下一帧出现，没有 80ms 淡入；窄窗是 20px。
  - 复制的 1.2 秒高亮是静态底色，动效留 M2。

#### S4 结果（2026-11-26）

- 游标从「天」改为 `(day, created_at, id)`：id 是 UUIDv7，处理同一毫秒内的排序；第一页仍以今天为上界，后续页从游标之后取，翻页不重不漏。
- `app.TimelinePage` 带 `Next`；新增 `TimelineAfter` / `TimelineAfterAsync`；boot 首屏 100 条。
- `ui.List` 的 `EndReached` + `NearEnd=8` 滚动加载；加载中防重入；追加时按 id 去重；到底把 `Next` 置空；失败保留游标并提示，可再滚一次重试。
- 顺带修复：后台回调里直接调 `Context.Toast` 在真实窗口里无效（它只能在构建视图时调用），改为排队到下一帧显示；删除撤销条与加载错误都走这条。
- 测试：store 同一天跨页（含同一毫秒的 id 决胜）不漏不重；app 页与 `Next`；view 加载更多、到底不再请求、失败保留游标并提示。`go test ./...`、`go vet ./...`、`go test -race ./internal/...` 通过。
- 性能抽查：临时用 1 万条 EntryView 在 `ui.NewTester` 里滚动，帧耗时约 1–3.5ms（首帧约 31ms，含测试数据构造与首布局），不进测试套件；真实 app 首屏 100 条、按页增长。
- 限制：滚动加载没有 150ms 后的底部 spinner（S10 已补上）；`EndReached` 只由用户滚动触发，首屏不会自动补满。
- 从这里开始日常使用；正式的一周验收仍在 M1 末尾。

#### S5 结果（2026-11-26）

- 写作行与就地编辑器都有标签行：`#标签` 11px `TextMuted`、末尾是带补全的输入框；Enter / 逗号提交、`Backspace` 在空输入时删最后一个、`×` 删除某个标签。标签是独立字段，不从正文解析 `#`。
- 补全列出已有标签（前缀优先、最多 8 个），也提供「新建 #…」；归一化沿用 `model.NormalizeTag`，大小写同键、重复不叠加、已知标签使用库里的展示名。
- 条目沿用元信息行显示标签，层级标签显示完整路径（如 `#Work/项目A`）；点击标签筛选已在 S7 接上。
- 草稿现在保存正文与标签：迁移 2 给 `drafts` 加 `tags`（JSON 展示名）；500ms 静默保存、启动恢复、退出前补写；提交成功后一起清空。
- 启动时读入全部标签作为补全来源；捕获、编辑、复制、恢复与勾选返回的标签都会并入列表。
- 测试：视图新增 10 个标签用例（Enter/逗号、归一化去重、补全、新建、Backspace 与 ×、提交带标签、层级展示、草稿保存/恢复、编辑器标签）；store 覆盖标签列表、草稿标签与 v1→v2 迁移；app 覆盖 `DraftState` / `Tags` / `SaveDraftWithTags`；boot 覆盖草稿标签与补全来源。`go test ./...`、`go vet ./...`、`go test -race ./internal/...` 通过。
- 证据：[写作行标签 · 浅色](./assets/s5-composer-tags-light.png) · [写作行标签 · 深色](./assets/s5-composer-tags-dark.png) · [补全](./assets/s5-tag-suggest-light.png) · [编辑器标签](./assets/s5-editor-tags-light.png)。
- 与设计的偏差：
  - 标签的 `×` 始终显示，没有做悬停/聚焦才出现；删除入口更直接，精修留 M2。
  - 补全浮层是框架 `ComboboxBase` 的样式，不是单独绘制的列表。
  - 补全列表包含暂时没有存活条目的标签；S7 的标签筛选树只列有存活记录的标签。
  - 已有标签时 `Tab` 会先经过各标签的 `×` 再到输入框；鼠标点击输入框更直接。

#### S6 结果（2026-11-26）

- 暂存先于事务：选中或拖入文件时先调 `app.Stage`，在后台用 `StageFile`（临时文件 → `fsync` → 改名 → 目录 `fsync`）把文件写进库；托盘先显示占位，落盘完成后换成附件。提交时只把 `app.Staged` 写进语句批，不再碰磁盘。中途移除或放弃的暂存会成为孤儿文件，按 [architecture](./architecture.md) 的既定策略不清理。
- 入口：展开态操作行右组的 26px 回形针打开系统文件选择器（可多选）；写作带与整块编辑器都接受从 Finder 拖入，拖入时显示虚线边与 `Surface` 底、文案「松开以添加附件」，拖到收起态会先展开。附件按钮与拖入共用同一条落盘与托盘路径。
- 托盘：48×48 方格；图片显示缩略图，文件显示文件图标 + 扩展名；每格右侧 `×` 移除。速记与编辑器共用。
- 条目：正文下方先图片后文件。单图不超过正文宽、最大高 320、等比、1px `Border` + 4px 圆角；多图两列、每格 200 高、`Cover` 裁切，最多 4 格，第 4 格盖「+N」；点击打开预览层。文件是 40px 纸带行（图标、文件名、大小），点击用系统默认 app 打开。文件缺失显示「文件缺失」且不可点；图片解码失败显示「无法显示这张图片」。
- 预览层：`DialogBase` 深色背板 + 居中图片，焦点陷阱；Esc、点背景或「关闭预览」关闭；「上一张图片 / 下一张图片」在边界禁用，标题栏显示文件名与 `1 / 3` 计数。
- 图片解码：`app.ThumbAsync` 在后台调 `library.Thumb`（先用 `.cache/thumbs/<id>_<边长>.png` 缓存，必要时解码原图用 CatmullRom 缩放），视图在主线程 `DecodeBitmapScaled` 一次并按「附件 + 边长」缓存；超过 96 项时释放最久未用位图的像素，缩略图缓存仍可随时删除。托盘、正文、预览分别用 128 / 1024 / 2048 三档。
- 编辑：托盘里可增删附件；移除只删引用不删文件；正文为空但有附件时仍可保存。复制沿用 S3 的文件复制，删除仍不删文件。
- HEIC 等不可解码图片按文件卡片处理：`library` 只把 PNG/JPEG/GIF/WebP/BMP 记为 `image`（同时补上 bmp/webp 解码器），其余 `image/*` 记为 `file`。
- 草稿仍只保存正文与标签；**尚未提交的附件不跨启动**。重启后托盘为空，已经落盘的暂存文件成为孤儿（见偏差）。
- 测试：library 覆盖 HEIC 降级；app 覆盖 `Stage`、只有附件的 Capture、编辑增删 Staged、Thumb 成功 / 原图缺失 / 坏图、`AttachmentExists` 与 `AttachmentPath`；view 新增 9 个附件用例（回形针提交、移除、拖入展开、图片与文件行、缺失不可点、预览切换与关闭、编辑器增删、HEIC 文件卡、尺寸文案）。`go test ./...`、`go vet ./...`、`go test -race ./internal/...` 通过。
- 证据：[写作行托盘 · 浅色](./assets/s6-composer-tray-light.png) · [深色](./assets/s6-composer-tray-dark.png) · [条目图片与文件行](./assets/s6-entry-attachments-light.png) · [多图网格 · 深色](./assets/s6-entry-grid-dark.png) · [预览层](./assets/s6-preview-light.png)。
- 与设计的偏差：
  - 附件不进入草稿：设计 §4.3 只规定正文的跨启动恢复；暂存文件不写进 `drafts`，重启后需要重新添加。
  - 托盘的 `×` 始终可见，且在方格右侧，不是悬停/聚焦才出现在右上角。
  - 图片加载前用固定高度占位，加载完成后的行高会跳一次；没有淡入。
  - 预览的大图在 UI 线程解码（后台只负责缩放与写 PNG），点击时可能有一次短暂停顿。
  - 拖入的虚线与底色取上一帧的 `FileDragOver`，比系统拖入指示晚一帧；文案与命中同帧。
  - 空正文的条目图片从首行开始，但时间槽的刻度线只在有正文时绘制。
  - `Tab` 会经过每个附件格与 `×`，再进入「记录」；鼠标操作更直接。

#### S7 结果（2026-11-26）

- 顶栏：主窗口改用 `TitleBarHiddenInset`，自绘 44px 顶栏（5px 朱红方块 + 11px `DAYLINE` 字标，右侧搜索、筛选与更多）；整条顶栏可拖动窗口，红绿灯由系统画在左侧，内容从顶栏下方开始。
- 搜索：点搜索图标或 `⌘F` 展开 240px（窄窗 200px）的 `SearchField`；输入停顿 150ms 后查询，输入法组合期间不触发。搜索正文与标签显示名，大小写不敏感、支持中文子串，范围是全部存活记录；结果按 `(day, created_at, id)` 键集分页，滚到底继续取，结果数来自 `COUNT(*)`。
- 结果仍按天分组：40px 日期头（22px 印章，今天实心、过去空心），结果列表的脊线是 1px 灰；写作行留在结果上方，提交会清除搜索与筛选、重新取未筛选首屏。命中摘要是正文上方一行 11px 纯文本（`Selection` 底高亮命中），Markdown 正文照常显示；正文没命中时退回标签名。
- 标签筛选：搜索行右侧的漏斗按钮打开浮层（搜索关闭时从「更多」菜单进入）；浮层里是筛选输入框与按层级缩进的标签树，只列有存活记录的标签并显示条数。选中一个标签即过滤，父标签包含子标签；激活时搜索行显示 `#标签 ×`，`×` 或 `Esc` 清除；可与关键词组合。条目里的标签也可以直接点击筛选。
- 键盘：`⌘F` 打开搜索；`Esc` 按「预览 > 搜索/筛选 > 编辑 > 速记 > 选中」逐层退出；关闭搜索后回到打开前的视口位置（按顶部记录的 id 近似恢复）。
- 本地化：`mygo.json` 启用 `i18n`（源语言 `zh-Hans`），新建 `locales/zh-Hans.json` 与 `locales/en.json`，`go tool mygo generate` 生成 `locales/catalog_gen.go`。视图的 `textFor` 只做查表；`State` 每帧用 `Context.Locale()` 解析语言（测试可用 `LangZh` / `LangEn` 固定），日期头月日与星期改用 `i18n.FormatDate`，随系统语言即时切换。
- 测试：store 覆盖正文/标签显示名/父标签/组合/`%` 转义、分页与标签使用计数；app 覆盖搜索结果的标签与附件、标签树、首屏；view 新增 7 个用例（150ms 防抖与计数、空结果与 `Esc`、父标签筛选、更多菜单、提交清除搜索、系统语言切换、点击条目标签筛选）。`go test ./...`、`go vet ./...`、`go test -race ./internal/...`、`go tool mygo vet .` 通过。
- 证据：[搜索结果 · 浅色](./assets/s7-search-light.png) · [深色](./assets/s7-search-dark.png) · [标签筛选](./assets/s7-tag-filter-light.png) · [窄窗搜索](./assets/s7-narrow-search.png)。
- 与设计的偏差：
  - 正文内区间高亮没有实现，用设计允许的摘要行降级；短正文会看到摘要与正文重复一遍。
  - 窄窗（<680px）隐藏结果数，有标签 chip 时搜索框按剩余宽度收缩。
  - 「更多」菜单里只有「按标签筛选」一项，点击后打开同一个筛选浮层；标签树没有直接嵌在菜单里。
  - 标签树是缩进的平铺列表，不是 `Tree` 控件，没有树形方向键导航。
  - 搜索结果仍是时间线条目（选中、`Enter` 编辑），没有单独的详情页或 Link 目标。
  - 搜索每页 100 条；结果数用数据库总数，可能大于已加载的行数。
  - 没有搜索中的 spinner；新结果回来前保留上一轮结果。
  - 结果日期头不做月历跳转（M2），只是分组标题。
  - 只提供 `zh-Hans` 与 `en` 两套文案；`zh-Hant` 会按 catalog 回退到源语言。

#### S8 结果（2026-11-26）

- 入口：「更多」菜单 →「回收站」，同一主窗口内切换；顶栏变成返回按钮 + 17px「回收站」+ 可清理计数 +「清理可删除项…」+ 更多。搜索、标签筛选与写作行在回收站里隐藏。
- 列表按删除日分组，组内按删除时间倒序；删除日头 40px、22px 空心印章，主副行与时间线同一字段顺序，脊线 1px 灰。时间槽显示删除时间，正文 16px `TextMuted`；附件只显示「N 个附件」，标签与「可清理」同为 11px `TextMuted`；点击行展开/收起只读全文。
- 行操作「恢复」/「彻底删除」在悬停或选中时出现在右侧约 104px 的操作区，右键菜单同样可达；选中行铺 `SurfaceHover`、刻度变朱红。恢复后条目回原日期（`created_at` / `day` 不变），5 秒 Toast「已恢复到 11月18日 · 查看」；「查看」回到时间线并把该条滚进视口。
- 彻底删除先弹原生确认（标题、正文、破坏性按钮），确认后 `DELETE` Entry 行，标签关联与附件行随外键级联删除，磁盘文件保留；取消不动。清理超过 30 天的条目同样先原生确认，按 `deleted_at < now - 30×24h` 删除并刷新列表。
- 回收站数据由 `app.Trash` 一次取完并补上标签与附件；返回时间线时恢复进入前的视口与选中，`Esc` 与返回按钮同效。
- 测试：store 覆盖彻底删除的级联行、拒绝删除存活记录、按时间清理；app 覆盖回收站读取与 `Purge` / `PurgeOld`；view 新增 7 个用例（删除日分组与附件计数、恢复与「查看」、彻底删除确认、取消保留、清理可清理项、点击展开全文、返回时间线）。`go test ./...`、`go vet ./...`、`go test -race ./internal/...`、`go tool mygo vet .`、`go tool mygo i18n check .` 通过。
- 证据：[回收站 · 浅色](./assets/s8-trash-light.png) · [深色](./assets/s8-trash-dark.png) · [空态](./assets/s8-trash-empty.png) · [窄窗](./assets/s8-trash-narrow.png)。
- 与设计的偏差：
  - 恢复条仍用框架 Toast，不是 v2 的纸面 chip；与 S3 的撤销条一致，样式留 M2。
  - 回收站一次取完全部条目，没有分页；条目很多时首帧会比时间线慢。
  - 行操作只在悬停/选中时出现；未选中时右侧 104px 留空，Tab 需要先选中行才能进入按钮。
  - 「查看」不是月历跳转，而是回到时间线并插入/滚动到该条；恢复更早的记录也能定位，但不会先加载中间页。
  - 删除日按**当前本地时区**从 `deleted_at` 推算，不保存删除时的时区偏移。
  - 30 天阈值按精确的 30×24 小时，不是日历日。
  - 回收站里的更多菜单只有「返回时间线」；导出与设置随 S9 加入。
  - 原生确认框在装配层后台线程弹出，headless 测试只覆盖回调分支。

#### S9 结果（2026-11-26）

- 设置窗口：独立工具窗口，520×560、固定大小、系统标题栏；单列滚动表单，分「通用 / 库 / 导出 / 关于」四节，分节标题 11px `TextMuted` + 1px 上边线，控件是 1px `BorderStrong` 的纸面按钮与框架分段控件。`⌘,` 与「更多 → 设置…」打开，再次打开只聚焦已有窗口。
- 通用：语言分段（跟随系统 / 简体中文 / English）通过 `App.SetLocale` 立即生效并写入配置，主窗口、设置窗口与 MyGo 自带文案一起切换；时间格式 24/12 存进共享 `ClockPrefs`，主窗口的时间槽立即重绘，并随 `config.json` 跨启动保留。日期与数字仍按系统区域用 `i18n` 格式化；12 小时制目前用固定的 AM/PM。
- 库：显示当前路径、「在 Finder 中显示」与「更改…」。换库三种结果：空文件夹先保存草稿、checkpoint，再复制数据库、WAL 与附件（跳过 `.cache`），用 `store.CheckReadable` 校验副本后切换；已有 `dayline.db` 的文件夹弹原生「打开这个库？」确认后校验并切换；其他文件拒绝。`Mobile Documents` / `CloudStorage` 路径直接拒绝。复制成功后设置页显示「旧库保留在：…」与 Finder 入口；任何失败都保留当前库。
- 换库由装配层新建主窗口并关闭旧窗口，设置窗口保持打开；旧库不删。新库会重新读草稿与首屏。
- 导出：入口「更多 → 导出…」、设置页「导出…」与 `⌘⇧E`；选择父目录时说明 `Dayline Export/` 会被替换。`app.ExportWith` 按天报告进度并检查 `ctx`，中途取消或失败会删掉临时目录，不留下半份导出。主窗口显示模态进度层与「取消」；设置页显示天数进度与取消。成功后写入配置的上次导出时间，主窗口显示「已导出 N 天、M 条记录」+「在 Finder 中显示」；失败提示不产生文件。
- 版本号在「关于」里显示；上次导出读配置，从未导出显示「从未导出」。
- 测试：library 覆盖目标目录三态、危险路径、复制数据库/附件/跳过缓存与清理副本；app 覆盖 `CopyLibraryTo`、副本校验、拒绝危险/非空目标、导出进度与取消；config 覆盖新字段往返；view 新增设置用例（四节、语言与时间、导出成功、复制换库与旧库提示、三种库错误、上次导出、12 小时时间槽、设置菜单与 `⌘,`、导出进度与取消）。`go test ./...`、`go vet ./...`、`go test -race ./internal/...`、`go tool mygo vet .`、`go tool mygo i18n check .` 通过。
- 证据：[设置 · 浅色](./assets/s9-settings-light.png) · [设置 · 深色](./assets/s9-settings-dark.png) · [复制库](./assets/s9-library-copy.png) · [导出进度](./assets/s9-export-progress.png)。
- 与设计的偏差：
  - 没有建立 App/File 原生菜单栏（File → Export、App → Settings）；入口是顶栏「更多」、设置页与快捷键。
  - 复制正在使用的库时先 checkpoint 再复制文件；极端的并发写入仍可能让副本不一致，副本会先校验，失败则保留当前库。复制前只保存草稿，编辑器里未保存的正文与暂存附件不跟随换库。
  - 换库通过新建主窗口并关闭旧窗口实现，不是在同一窗口内换数据源；窗口尺寸状态可能被旧窗口的关闭覆盖。
  - 目标位置只做 `Mobile Documents` / `CloudStorage` 路径判断，没有 statfs 非本地卷检查。
  - 12 小时制当时用 `3:04 PM`，没有按语言本地化「上午 / 下午」；S10 已改为 CLDR `jm`，中文显示「上午10:00」。
  - 导出成功用 Toast，不是原生 alert；设置页的导出/复制成功用页内提示。
  - 进度按「天」报告，单天里的附件复制没有更细粒度；导出取消在复制大附件时要等当前文件结束。
  - 已经打开的设置窗口不会收到从主窗口发起的导出所更新的「上次导出」时间。

#### S10 结果（2026-11-26）

- 时间格式：12 小时制改用 CLDR 的 `jm` 骨架与显式 `HourCycle`，中文「上午10:00 / 下午2:32」、英文「10:00 AM」；24 小时仍是「10:00」。12 小时制时时间槽加宽（宽窗 60、窄窗 56）并相应右移脊线与正文列，避免换行或压住脊线。日期与数字仍走系统区域。
- 错误态：主窗口的操作失败从 Toast 改为底部就地面板（1px `Danger` 边、`Surface2` 底、12px `Danger` 文案、`RoleStatus`），带「重试」与「关闭」；搜索、分页、导出失败可原地重试，其余可关闭。设置页继续用节内错误，启动失败继续用原生 alert；成功提示仍用 Toast（撤销、恢复、导出完成、清理条数）。
- 加载：分页与搜索结果超过 150ms 时在列表底部显示一行 12px `Spinner` + 「加载中…」，150ms 内不显示；加载结束或失败即移除。首屏仍在窗口出现前完成。
- 测试补口：12 小时制中文/英文、150ms spinner、错误条重试/关闭、搜索失败、回收站加载/恢复/彻底删除失败、导出失败、设置英文、设置导出失败、迁移失败的启动文案；此前的提交 / 编辑 / 附件缺失 / 解码失败 / 库位置错误测试保持通过。
- 性能手测（临时测试，不进套件）：1 万条 EntryView 在 760×820 的 `ui.NewTester` 里首帧约 35ms（含测试数据与首布局），连续滚动 80 帧平均约 1.7ms、最慢约 3.7ms；4200 字正文首布局后折叠帧约 0.22ms、展开帧约 0.67ms。
- 错误态清单（设计 §9.3）逐项：提交磁盘满/只读/其他与编辑保存失败有内联错误和测试；导出失败有错误条与重试；附件缺失与图片解码失败有条目内占位；库损坏、迁移失败、版本过高在启动前原生提示；库位置被拒、复制/切换失败在设置页内联；迁移进行中没有界面。主窗口错误不再用 Toast。
- 视图测试清单：§15 中属于 M1 的状态都有用例；月历、边缘书签/面板、Reduce Motion/Transparency 与 1200px 宽属于 M2/M3，未在 M1 落地，不计入本次收口。
- 证据：[错误条](./assets/s10-error-bar.png) · [英文窄窗与 12 小时制](./assets/s10-english-narrow.png)。
- 仍然留在 M2 的明确项（不是 S10 遗留）：撤销/恢复的纸面 chip、正文内搜索区间高亮、原生 App/File 菜单栏、非 cgo 的 HEIC 解码、结构化编辑、动效精修。S6 的「暂存附件不进入草稿」也继续按 M1 的取舍保留。

### 3.2 范围

**做**：虚拟化时间线（按天分组、吸顶日期头、倒序）、速记写作行（多行 Markdown 源、标签补全、拖入附件、⌘↩）、Markdown 渲染（含任务勾选）、图片内联与预览、文件卡片与系统打开、编辑（Markdown 源）、复制、软删除、回收站、删除撤销条与 ⌘Z、悬停 `···` 操作、搜索（关键词 + 标签组合）、草稿恢复、整库导出、设置（库位置、时间格式、语言、上次导出）、错误与降级状态。

**不做**（已在路线图中排到 M2/M3）：月历跳转与 ⌘K、正文内搜索命中高亮（S7 只做了摘要行）、结构化编辑（任务逐行 / 图片说明 / 引文出处）、标签管理界面、动效与悬停精修、边缘书签与面板、音频。

**M0 遗留，M1 一并收**：

- 视图文案已集中在 `locales/` 并跟随系统语言（S7 完成）；`internal/view/text.go` 只保留查表与日期格式。
- 窗口已用 `hiddenInset` 与 44px 顶栏（S7 完成）；Composer 不依赖顶栏。
- 时间线首屏 100 条；S4 已接上 `(day, created_at, id)` 游标与 `EndReached` 滚动加载。
- 第二实例目前只聚焦主窗口，M3 改成唤起边缘面板。

### 3.3 视觉

M1 **落地 v2 的几何与主题 token**，因为脊线决定内容列的 x 坐标，后补等于重排：

- 主题：暖纸 / 墨 / 弱化 / 边线 / 朱红 / 危险，浅深两套，全部从 `Context.SetTheme` 派生；不在控件里硬编码色值。
- 自绘三件套：日期印章、脊线（今天 2px 朱红 / 过去 1px 灰）、"现在"刻度。
- 布局：760×820，内容列 680，时间槽 48，脊线 x=56，正文 x=88 宽 520；窄窗按 [ui-design.md](./ui-design.md) §12。
- 字体分工：日期数字衬线、正文系统无衬线 16px、时间与标签 SF Mono 11px。

**不做**：过渡动效、悬停微交互、Reduce Motion 的完整适配——这些属于 M2 的精修，但状态本身（悬停、选中、展开）在 M1 就要正确。

### 3.4 交互细节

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

## 7. M3 · 边缘面板首版（2026-11-27）

能力验证、窗口模型与取舍见 [ADR-0009](./adr/0009-edge-panel-second-host.md)。一次性的 `cmd/edge-spike` 验证后已删除。

**实现**

- `cmd/dayline/edge.go`：rail / preview / panel 三个 `Panel`；rail 36px 贴右缘、preview 300px、panel 340px；位置由 `Screen.DisplayNearestPoint` + `WorkArea` + `SetBounds` 计算。
- rail 与 preview 用 `ShowInactive`，不拿键盘；panel 用 `Show`，拿键盘但不激活前台 app；panel 的 `OnBlur` 在未钉住时收起，`Esc` 与关闭按钮同样收起。
- 启动只创建 rail/preview/panel 与托盘，不建主窗口；主窗口按需创建，关闭只是隐藏；`App.OnActivate`（点 Dock）与托盘可再次打开；二次启动切换面板；`⌥D` 切换；退出时两个宿主的草稿都落盘。
- `internal/view/edge.go`：`NewEdgeState` 派生只读宿主；`RailView` / `PreviewView` / `PanelView`；面板复用 `headerRow`、`entryRow`、`nowTick`、`composerBlock`、`metaRow` 与 Markdown；只读行不挂编辑/删除菜单，点行回调主窗口定位。
- 面板打开时重取一页并重读草稿；两个宿主共享 `Actions`，提交后通过 `OnCaptured` 互相并入。

**第一轮视觉精修（与 M3 一起）**

- 设计 token（字体/字号/间距/圆角/控件高度）、调色板补 `SealText`/`SealFrame`/`Warning`/`Success`/`Scrim`、深色印章修正。
- 图标集与 `iconButton`/`paperHover`/`paperFocus`；回收站日期头改 Column；搜索失败不再叠空态；编辑器错误可重试；文件行与预览标题截断；设置改 24px 栅格与纸面分段；列表移动 180ms；紧凑吸顶条。
- `devtools/seed`（示例库）与 `devtools/shots`（无窗口渲染截图）作为可重复的视觉验收工具。

**验证**

- `go test ./...`：189 个测试通过；新增边缘渲染、面板速记、回调、状态隔离与草稿消费 5 个视图测试。
- `go vet ./...`、`go tool mygo vet .`、`go tool mygo i18n check .` 通过。
- 真机：在 Chrome 前台时 rail 可见且不抢键盘；340px 面板覆盖在其他 app 上，前台仍是 Chrome；二次启动切换面板；`⌥D` 注册成功；托盘图标出现。
- 独立视觉评审：两轮；主窗口、窄窗、面板、书签、预览 8.5/10，设置 8/10，无 high。复评确认整块日期头在首屏、速记行与控制右缘对齐、吸顶条脊线、更早日期副行只留星期。

**仍待**

- 两轮独立视觉评审完成：主窗口、窄窗、面板、书签、预览 8.5/10，设置 8/10，无 high。`⌥D` 的真实按键复核。
- 全屏 app 与多显示器真机走查。
- 面板与主窗口的实时联动（当前只在面板打开时重取）。
- 六处动效里剩余五处；引文宋体与空心勾选框受 MyGo Markdown 主题限制。
