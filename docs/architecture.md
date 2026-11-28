# 架构

> 本文描述 Dayline 如何被构建。产品范围见 [PRD](./PRD.md)，数据结构见 [data-model](./data-model.md)，工程纪律见 [conventions](./conventions.md)。

## 技术栈

| 项 | 选择 |
|---|---|
| 语言 | Go（要求 **1.27.3+**） |
| 框架 | [MyGo](https://github.com/egoist/mygo) `github.com/egoist/mygo`，**native Go UI** 模式 |
| 界面 | `ui` 包直接绘制，无 webview、无 HTML/CSS/JS、无 IPC |
| 存储 | MyGo SQLite 插件（Zig 编译的 SQLite，无 cgo） |
| 平台 | macOS 优先（最低版本沿用 MyGo 默认 `12.0`） |
| 语言 | 中文（zh-Hans）+ 英文 |
| Module | `github.com/nsxzhou/dayline` |

选择 native UI 而非 web 前端的完整论证见 [ADR-0001](./adr/0001-native-go-ui.md)。

## 进程与线程模型

Dayline 是**单进程**的桌面应用：主窗口按需创建，设置是独立的工具窗口，边缘书签/预览/面板是三个非激活 `Panel` 辅助窗口，都不是第二个主窗口。

- `App.Run()` 必须运行在被锁定的主线程上；所有平台调用与事件回调都在主线程。
- 视图是**应用状态的纯函数**，每帧重建；因此任何可能阻塞的工作（读写文件、解码图片、查询数据库）都不能在视图函数里同步执行。
- 慢操作走 `mygo` 的 `postMain` / `onMain` 或显式 goroutine，结果回到主线程再触发重绘。
- v1 **不使用** `mygo.WatchFiles`：库是应用独占的，外部改动不是需要支持的场景。若将来引入外部编辑，再在此处补一节。

## 包分层

依赖方向严格单向，**从下往上**：

```
internal/model     领域类型与不变量，不 import 任何 IO
internal/id        叶子包：UUIDv7（只依赖 google/uuid）
       ↑
internal/store     SQLite 打开、迁移、CRUD 与查询
internal/library   库目录、附件落盘、缩略图缓存
       ↑
internal/app       用例编排：Capture、Edit、Copy、Delete、Restore、Export
       ↑
internal/view      视图函数（依赖 app 暴露的接口，不直接碰 store）
       ↑
cmd/dayline        进程入口：单实例、窗口创建、依赖装配
                  另用 internal/config 读写设置文件
```

约束：

- `model` 不 import 除标准库与 `golang.org/x/text/unicode/norm` 以外的任何包。
- `id` 与 `config` 是叶子包：前者只依赖 `google/uuid`，后者只依赖标准库，都不 import 本项目其他包。
- `store` 只对外暴露值类型与接口，不泄漏 `sqlite.Rows`。
- `view` 不 import `store`，只通过 `app` 的接口取数据。这样视图测试可以喂假数据。
- 包名用 `view` 而不是 `ui`，避免与 `github.com/egoist/mygo/ui` 撞名；在 `view` 里 import 框架时使用别名 `myui`。
- 不使用 `internal/timeline` 之类的名字：MyGo 的 `ui.Timeline` 是**动画时间轴**，语义完全不同。

## 数据流

一次 Capture：

```
view 收集草稿（正文/标签/待落盘附件）
  → app.Capture(cmd)
      → library.StageFile()          把文件复制进库、fsync、返回相对路径
      → store.CreateEntry(batch)     一个语句批内写 entries + tags + entry_tags + attachments
  → view 清空草稿、刷新时间线
```

任何一步失败：事务回滚，草稿**保留**在输入框里，向用户显示可读错误。附件文件可能成为孤儿——这是有意接受的结果。

## 耐久性不变式

**这条不变式优先于其他一切设计取舍：**

> **先把附件文件完整写到磁盘并 fsync，再在数据库事务中写入引用它的记录。**
> 反过来的话，崩溃会留下指向不存在文件的记录，而记录是无法自动修复的；反过来只会留下没人引用的文件，可以安全回收。

配套约定：

- SQLite 使用 WAL 模式与 `synchronous = NORMAL`。
- 一条 Entry 的完整写入（含标签关联、附件行）在**单个事务**内完成。
- 数据库文件与附件目录必须位于同一块本地磁盘。**不支持**把库放在 iCloud Drive、网络盘或任何可能乱序同步的位置（WAL 附属文件在乱序同步下会损坏数据库）。
- Entry 采用软删除，因此数据库不会因为用户操作而收缩；物理清理是独立的、显式的维护动作。

## 资源纪律

- **图片**：解码一次，缓存位图；离开视口后调用 `ReleasePixels` 释放 CPU 与 GPU 内存。禁止在视图函数中解码。
- **缩略图**：写入 `Library/.cache/thumbs/`，可随时删除重建，不参与备份与导出。
- **列表**：时间线必须使用虚拟化列表（`ui.List`；日期头随内容滚走，滚过后由列表顶部的 40px 紧凑条接管；搜索与回收站的 40px 日期头仍用 `ListState.Header`），不允许把全部 Entry 塞进普通滚动容器。
- **长正文**：单条正文超过约 5000 字时，列表内折叠显示，点开才渲染完整内容。

## 窗口模型

| 阶段 | 窗口 |
|---|---|
| M1 | 单个主窗口（最小约 480×600，可缩放） |
| M3 | 右缘 36px 书签 + 300px 悬停预览 + 340px 面板（三个 `Panel`）+ 托盘 + `⌥D`；主窗口按需创建 |

启动只显示书签，不创建主窗口；书签与预览用 `ShowInactive`，不拿键盘；面板用 `Show`，拿键盘但不激活前台 app。主窗口关闭即销毁并保持静默（不随 `App.OnActivate` / `⌘Tab` 自动重开），托盘、边缘入口与原生菜单栏可再次按需创建打开。取舍见 [ADR-0009](./adr/0009-edge-panel-second-host.md)。

M1 的所有逻辑必须能在"没有面板"的前提下工作，面板是同一套视图的第二个宿主，不是第二套实现；两个宿主各有自己的 `ui.List`、选择与滚动，共享数据、草稿与用例。

## 单实例与启动

- 启动时申请单实例锁；第二次启动切换已有实例的面板。
- 启动顺序：打开库 → 检查并执行迁移 → 加载草稿与首屏 → 创建 rail/preview/panel → 显示书签；主窗口在第一次需要时创建。
- 退出走托盘或 `⌘Q`；关主窗口只是隐藏。退出前两个宿主的草稿都会落盘。
- 迁移失败：**不启动界面**，弹出可读错误对话框并保留原库文件，绝不带着半迁移的库进入应用。

## 设置与身份

| 项 | 值 |
|---|---|
| App 名称 | Dayline |
| slug | `dayline` |
| bundle identifier | `com.zhouzirui.dayline` |
| 版本 | `0.1.0`（M1 起） |
| 签名 | 开发阶段 ad-hoc；不分发，因此不公证 |

设置项（v1）：库位置、时间格式（24/12 小时）、界面语言、上次导出时间（只读展示）。

设置持久化在 `App.Path(mygo.PathUserData)` 下的配置文件中，**不进库**——库要能被单独复制和迁移。

## 错误与降级

| 情况 | 行为 |
|---|---|
| 库文件不存在 | 视为首次启动，创建新库 |
| 库文件损坏 | 不自动重建；提示路径并建议从时间机器或最近导出恢复 |
| 附件文件缺失 | 条目正常显示，附件位置显示"文件缺失"占位，不阻塞其他内容 |
| 写入失败（磁盘满/只读） | 事务回滚，草稿保留，显示错误 |
| 导出目标不可写 | 中止导出，不产生半份导出目录 |
| 迁移版本高于程序支持 | 拒绝启动，提示升级 app |

## 与 Obsidian 插件的模块映射

| 插件模块 | 新归属 |
|---|---|
| `parser/`（正则解析隐藏 JSON） | **删除**——不再有 Markdown 存储 |
| `storage/timelineRepository` | `internal/store` + `internal/app` |
| `storage/attachments` | `internal/library` |
| `storage/frontmatter` | **删除**——由数据库取代 |
| `index/TimelineIndexService` | **删除**——由 SQL 索引与查询取代 |
| `index/filterTimeline` | `internal/store` 的查询构造 |
| `reading/daylineQuery`（代码块） | **删除**——Obsidian 专属 |
| `reading/renderTimelineMetadata` | **删除**——Obsidian 专属 |
| `quick-check-in/` | `internal/view` 的速记输入组件 |
| `views/timeline/composer/` | `internal/view`（含录音逻辑剔除） |
| `components/`（React） | **重写**为 native 视图函数 |
| `settings/` | `internal/app` 的设置用例 + `internal/view` 的设置窗口 |
| `i18n.ts` | MyGo 的 locales 目录 |

保留的是**产品行为**，不是代码。任何直接搬过来的 TS 逻辑都要在 Go 里重新表达一次。
