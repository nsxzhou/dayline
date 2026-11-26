# 工程约定

> 这份文件的目的是让半年后的代码仍然像一个人写的。它不是风格偏好，是约束。

## 分层边界

```
cmd/dayline → internal/view → internal/app → internal/library → internal/store → internal/model
```

- 依赖只能**向左**。任何反向 import 都是错误，包括"就这一次"。
- `internal/model` 不 import 除标准库与 `golang.org/x/text/unicode/norm` 外的任何包，不认识 SQLite，也不认识 MyGo。唯一的例外是 NFKC：标签归一化需要它，而且它是纯计算，不引入 IO。
- `internal/store` 返回值和参数只用 `model` 里的类型与标准库类型，**不暴露** `sqlite.Rows`、`Rows.Values` 之类的东西。
- `internal/view` 不 import `store`。它拿到的数据来自 `app` 暴露的只读接口，这样视图测试可以喂构造好的假数据。
- `cmd/dayline` 只做装配：读配置、开库、迁移、建窗口、启动。**不允许**在这里写业务逻辑。

命名上的两条禁令：

- 我们的界面包叫 `view`，不叫 `ui`。import 框架时写 `myui "github.com/egoist/mygo/ui"`。
- 不要新建叫 `timeline` 的包。MyGo 的 `ui.Timeline` 是动画时间轴，同名词会造成持续误读。领域里的"时间线"是 `view` 里的一个视图函数，不是包。

## 领域类型

- `model` 里的类型是不可变的值语义优先；需要修改时返回新值，而不是到处改字段。
- 时间统一用 `time.Time`（UTC）在层间传递，写库时转毫秒整数。**禁止**在层间传 `int64` 毫秒时间戳——那是存储细节。
- `model` 里不出现 `sql.NullString`、`*string` 用来表示"可空"这种数据库概念；用具体的领域类型（例如 `DeletedAt *time.Time` 是可以的，因为它在领域里有含义）。

## 数据库

### 迁移

```go
type Migration struct {
    Version    int
    Statements []string // 每个元素恰好一条语句，按顺序在单个事务内执行
}
```

（MyGo v0.10.0 的 SQLite 插件没有 `*sql.Tx`，事务是一次性的语句批，见下节。）

规则：

- 版本号从 1 开始，**永不复用、永不删除**。即使某个迁移写错了，也新增一个迁移修正它，而不是改历史。
- 每个迁移在独立事务里执行，成功后写回 `PRAGMA user_version`。
- 迁移里禁止读业务数据做决策（例如"如果某列存在就跳过"）——只按版本号顺序执行。
- 迁移只前向。回退靠恢复备份。
- 新增列一律允许 NULL 或带默认值，避免迁移在已有数据上失败。

### 查询

- 所有常规查询必须显式带 `deleted_at IS NULL`。回收站相关查询是唯一例外，且必须命名为 `...InTrash`。
- SQL 写在一处（`internal/store` 下的常量或构造函数），不要散落在 `app` 或 `view`。
- `Rows.Values` 是 `[][]any`，扫描必须显式按列名/位置取值并检查类型。没有 ORM，也不要写一个半成品的。
- 禁止在事务里做 I/O（文件读写、图片解码）。附件的落盘发生在事务**之前**。

### 事务模型

MyGo 的 SQLite 插件只提供 `DB.Transaction(ctx, []Statement)`：`BEGIN IMMEDIATE`、按列表顺序执行、任一失败整体回滚、**事务内不能读**。因此：

- 事务涉及的语句在调用前**全部算好**，包括每条的参数。
- 主键全部在 Go 侧生成（UUIDv7），不依赖 `LastInsertID`。
- 需要"按唯一键取 id"时用 SQL 解析，不先查后插：
  ```sql
  INSERT INTO tags (key, name, created_at) VALUES (?, ?, ?) ON CONFLICT(key) DO NOTHING;
  INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?;
  ```
- `Execute` 一次只跑一条语句，且拒绝事务控制、`ATTACH`、`VACUUM INTO`；不要试图拼接多语句脚本。
- 查询一次返回全部行：列表查询必须带 `LIMIT`，导出按年分批。

### 耐久性

- 写入顺序：附件文件 → fsync → 数据库事务。违反这条的代码不接受，见 [architecture.md](./architecture.md#耐久性不变式)。
- `journal_mode = WAL`、`synchronous = NORMAL`、`foreign_keys = ON` 在打开连接时设置并断言。
- 任何"顺手清理孤儿文件"的逻辑必须在独立、显式、可撤销的操作里，不在正常写入路径上。

## 视图

- 视图是**状态的纯函数**：`func (s *State) View(c *myui.Context)`。视图函数里不做 I/O、不开 goroutine、不持有跨帧的可变引用。
- 任何超过 1ms 的工作（解码图片、查询、写文件）都通过 `app` 的异步接口发起，结果回主线程后触发重绘。
- 列表必须虚拟化。按天分组的吸顶标题用 `ListState.Header`，不要用嵌套滚动容器模拟。
- 每个可交互元素都要有 `Label` 与 `Role`；自定义控件必须显式声明无障碍状态（`Checked`、`Expanded`、`Value`）。这不是可选项。
- 布局与样式用可链式调用的选项表达，不引入"主题 DSL"或自定义样式层。颜色与字号从 `c.Theme()` 取，不硬编码。

## 测试

三层，缺一不可：

1. **`model` 的单元测试**：不变量、时间推导、标签归一化。纯函数，无依赖。
2. **`store` 的集成测试**：用 `:memory:` 或临时文件库，覆盖每个迁移、每个查询与事务回滚。
3. **视图测试**：`ui.NewTester(view, w, h)`，覆盖空态、正常列表、回收站、错误态、输入与提交。用 `Tester.Compose` 验证中文输入法路径。

视图测试是框架升级时的**唯一回归网**（见 [ADR-0006](./adr/0006-ride-the-framework.md)）。任何新增界面状态都必须有对应的测试，否则升级时无从判断是否被破坏。

## 资源

- 图片：解码一次 → 缓存位图 → 离开视口 `ReleasePixels`。视图函数中禁止 `os.ReadFile` + 解码。
- 缩略图写入 `Library/.cache/thumbs/`，可以随时删除。缓存命中失败必须退回解码原图，不能显示空白。
- 任何持有 GPU 资源的对象都要有明确的释放时机；宁可重建，不要泄漏。

## 框架升级流程

MyGo 的 native UI 在 v0.10.0 时只有约 7 周历史，已发生过多次破坏性变更。

**策略：跟随最新版，但每次升级都是一次受控操作。**

1. `go get github.com/egoist/mygo@latest`，记录旧版本与新版本。
2. 跑全部三层测试。视图测试失败意味着 API 行为变化，不是"要调一下测试"。
3. 阅读 release notes，把破坏性变更点写进 `docs/risks.md` 的"已发生的变更"小节。
4. 手动走查一遍：启动、记录、编辑、删除、恢复、导出、切换语言与深色模式。
5. 升级完成后再提交，不要与功能改动混在同一个提交里。

不允许"先升了再说，有问题再修"。

## 错误与日志

- 面向用户的错误消息必须说**发生了什么**和**可以做什么**，不出现 Go 的 error 字符串直出。
- 内部错误带上下文包装（`fmt.Errorf("capture: stage attachments: %w", err)`）。
- 日志不写正文内容、不写文件名列表——这个 app 的数据是私人的。
- 崩溃与不可恢复错误写入用户数据目录下的日志文件，保留最近 5 个。

## 依赖

- 能用标准库就不引依赖。MyGo 本身已经很大，额外的库必须换来明确的东西。
- 允许小而稳的库（例如 UUIDv7 用 `github.com/google/uuid`），不手写加密相关的格式与位运算。
- 每新增一个依赖，在本节记一行：包名、用途、为什么标准库不行。没有这一行，依赖不合并。

| 依赖 | 用途 | 为什么标准库不行 |
|---|---|---|
| `github.com/google/uuid` | 生成 UUIDv7（`internal/id`） | 标准库没有 UUID，手写版本位与单调性容易出错 |
| `golang.org/x/text` | 标签键的 NFKC 归一化 | 标准库没有 Unicode 规范化 |
| `golang.org/x/image` | 缩略图缩放（CatmullRom） | 标准库没有图像缩放 |

## 语言

- 文档中文。标识符、提交信息、日志字段用英文。
- 代码注释中文，只写"为什么"；不写"这段代码做什么"——那是代码自己的事。
- 面向用户的文案不在此列，走 locales（见下）。

## 本地化

- 所有面向用户的文案走 MyGo 的 locales 目录（`en`、`zh-Hans`），代码里不留裸字符串。
- 中文与英文两套必须同时完整。新增文案若只有一种语言，视为未完成。
- `locales/catalog_gen.go` 由 `go tool mygo generate` 生成，不手改；改文案只改 `locales/*.json` 并重新生成。
- 日期与数字格式跟随系统区域，不手工拼接。
