# 数据模型

> SQLite 是唯一真相源。Markdown 是正文格式与导出格式，不是存储格式（见 [ADR-0002](./adr/0002-sqlite-over-markdown.md)）。

## 库的物理形态

```
Dayline/                      ← 用户选择的目录，默认为 ~/Documents/Dayline
├── dayline.db                ← SQLite，WAL 模式
├── dayline.db-wal            ← 运行时存在
├── dayline.db-shm            ← 运行时存在
├── attachments/              ← 附件，按年月分目录
│   └── 2026/11/<uuid>_<原文件名>.png
└── .cache/thumbs/            ← 缩略图缓存，可随时删除，不参与备份与导出
```

整个目录可以被复制到另一台机器上直接使用——这是"库即备份单位"的含义。`.cache/` 可以不同步。

## Schema（版本 2）

```sql
PRAGMA user_version = 2;
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE entries (
  id            TEXT    PRIMARY KEY,            -- UUIDv7，同时具备唯一性与时间有序
  created_at    INTEGER NOT NULL,               -- Unix epoch 毫秒（UTC），唯一的时间真相
  day           TEXT    NOT NULL,               -- 'YYYY-MM-DD'，创建时本地日历日，物化存储
  tz_offset_min INTEGER NOT NULL,               -- 创建时本地时区偏移（分钟），用于原样重现
  body          TEXT    NOT NULL DEFAULT '',    -- Markdown 源文本
  updated_at    INTEGER NOT NULL,               -- 最后修改时间（毫秒）
  deleted_at    INTEGER                         -- NULL = 存活；非 NULL = 在回收站
);

CREATE INDEX idx_entries_day      ON entries (day DESC, created_at DESC);
CREATE INDEX idx_entries_live     ON entries (deleted_at) WHERE deleted_at IS NOT NULL;
CREATE INDEX idx_entries_alive_id ON entries (id)         WHERE deleted_at IS NULL;

CREATE TABLE tags (
  id         INTEGER PRIMARY KEY,
  key        TEXT    NOT NULL UNIQUE,   -- 归一化键：小写、层级用 '/'，如 'work/project-a'
  name       TEXT    NOT NULL,          -- 展示名，保留用户输入的大小写
  created_at INTEGER NOT NULL
);

CREATE TABLE entry_tags (
  entry_id TEXT    NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  tag_id   INTEGER NOT NULL REFERENCES tags(id)    ON DELETE CASCADE,
  PRIMARY KEY (entry_id, tag_id)
);

CREATE INDEX idx_entry_tags_tag ON entry_tags (tag_id);

CREATE TABLE attachments (
  id            TEXT    PRIMARY KEY,            -- UUIDv7
  entry_id      TEXT    NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  kind          TEXT    NOT NULL,               -- 'image' | 'file'
  rel_path      TEXT    NOT NULL,               -- 相对库根：attachments/YYYY/MM/<id>_<原名>
  original_name TEXT    NOT NULL,               -- 用户原始文件名，用于显示与导出
  mime          TEXT    NOT NULL,
  size_bytes    INTEGER NOT NULL,
  sha256        TEXT,                           -- 预留：内容去重。v1 不写入
  created_at    INTEGER NOT NULL
);

CREATE INDEX idx_attachments_entry ON attachments (entry_id);

CREATE TABLE drafts (
  id         INTEGER PRIMARY KEY CHECK (id = 1),  -- 有且只有一条
  body       TEXT    NOT NULL,
  updated_at INTEGER NOT NULL,
  tags       TEXT    NOT NULL DEFAULT ''          -- 版本 2：JSON 数组，标签展示名
);
```

## 字段语义

### `entries.day`：物化的派生列

`day` 表示**创建那一刻的本地日历日**。它由 `created_at` 与 `tz_offset_min` 共同决定，写入时计算一次，之后**永不重算**。

为什么不建 `days` 表：Day 不是实体，没有自己的属性，也不需要被引用。它只是 Entry 的一个分组维度。

为什么又要在 `entries` 上存一列：分页、按天分组、按日期过滤都需要走索引；如果每次查询都用 `strftime(..., 'localtime')` 或 Go 侧计算，索引就失效了。所以它是**物化的派生值**，不是实体。

为什么写死不重算：用户在跨时区旅行时，"当时是哪天"应当是记录发生时的本地日期，而不是回看时的。重算会让历史记录在时区变化后悄悄改写。

### `entries.tz_offset_min`

存偏移而不是时区名，因为 v1 只需要"原样重现当时的时间"。如果将来要做"按当前位置重新解读"，那是另一个功能，需要新的列，不是改这一列的含义。

### `entries.body`

Markdown 源文本。数据库不解析它，只在 FTS5 升级后（见下）建立索引。

允许为空：一条只有图片的 Entry 是合法的。

### `entries.deleted_at`

软删除标记。所有常规查询都必须带 `deleted_at IS NULL`。回收站视图是唯一不带这个条件的读取路径。

删除 Entry **不删除** `attachments` 行，也**不删除**磁盘文件。理由：附件是用户数据，误删记录不应该连带丢失原图。

schema 里 `attachments.entry_id` 上的 `ON DELETE CASCADE` 只在将来"物理清理"（彻底删除一条回收站里的 Entry）时才会触发，软删除路径永远不会走到它。注意：即使行被级联删除，磁盘上的文件仍然保留。

### `tags.key` 与 `tags.name`

- `key` 是归一化键：`NFKC` → 小写 → 去除首尾空白 → 层级分隔符统一为 `/` → 合并连续 `/`。
- `name` 保留用户输入的原始形态，用于展示。
- 唯一性建在 `key` 上。`Work` 与 `work` 是同一条标签。
- 标签管理已支持重命名（含 `parent/*` 子标签级联）、碰撞/显式合并（`INSERT OR IGNORE` 迁移关联并删除旧标签）、删除（仅解除含回收站在内的 `entry_tags` 关联，不删除任何 Entry）与清理 0 引用未使用标签。

### `attachments.kind`

`image` 只表示**可以内联显示的图片**：PNG、JPEG、GIF、WebP、BMP，也就是当前解码器确实能打开并生成缩略图的格式。HEIC/HEIF、TIFF、AVIF、SVG 等 MIME 同为 `image/*` 但解码不了的文件一律记为 `file`，按文件卡片显示、交给系统默认 app 打开。两者的区别只在展示方式，不改变"附件是用户数据"的语义（见 [implementation-plan](./implementation-plan.md) 的 S6 结果）。

### `attachments.rel_path`

相对库根的路径，**不存绝对路径**。这样库目录整体移动后数据依然有效。

文件名格式：`attachments/YYYY/MM/<attachment-id>_<sanitized-original-name>`。`<attachment-id>` 是 UUIDv7，保证唯一性；原文件名只用于人类可读。

### `attachments.sha256`

预留列。v1 不写入、不索引、不参与任何逻辑。将来做附件去重或完整性校验时启用，不需要改表。

### `drafts`

只有一行。正文或标签变化后约 500ms 写入，启动时读取。提交成功后整行清空。
`tags` 是 JSON 数组的展示名，保留用户添加顺序；读取时归一化去重。

## 时间语义

| 规则 | 决定 |
|---|---|
| 时间真相 | `created_at`（UTC 毫秒）。其余时间字段都是它的派生量 |
| 排序 | `ORDER BY day DESC, created_at DESC` |
| 补记 | **不支持**。Entry 的时间永远是它被创建的时间 |
| 跨午夜 | **不做顺延**。23:59 的记录属于 23:59 那天，凌晨 2 点的记录属于凌晨 2 点那天 |
| 编辑 | 修改正文/标签/附件**不改变** `created_at` 与 `day`，只更新 `updated_at` |
| 复制 | 生成新 Entry，时间与 `day` 取**当下**；标签与附件复制一份 |

这几条是产品语义，不是实现细节。任何"智能归属到前一天"的改动都需要先改本文。

## 迁移机制

- 版本号存在 SQLite 的 `PRAGMA user_version`，不使用额外的迁移表。当前版本 2：迁移 2 给 `drafts` 加 `tags`。
- 迁移是 Go 代码里的一个有序切片：`[]Migration{Version, Statements []string}`；每个元素恰好一条语句。
- 启动时读取 `user_version`，顺序执行 `Version > current` 的迁移，**每个迁移在独立事务内**，成功后写回 `user_version`。
- 迁移只允许**前向**。没有 down migration——回退靠恢复备份文件。
- 迁移期间不创建窗口。失败则退出并保留原库文件。
- 库的 `user_version` 高于程序支持的最高版本时，拒绝启动。

## 查询模式

v1 需要支持的全部读取：

| 场景 | 查询 |
|---|---|
| 今天 | `WHERE day = ? AND deleted_at IS NULL ORDER BY created_at DESC` |
| 最近 N 天（时间线分页） | 第一页 `WHERE day <= ? AND deleted_at IS NULL ORDER BY day DESC, created_at DESC, id DESC LIMIT ?`；后续页用 `(day, created_at, id)` 键集 |
| 按标签 | join `entry_tags` on `tag_id = ?` |
| 按标签前缀（层级） | `tags.key LIKE 'work/%'` |
| 标签列表（补全） | `SELECT id, key, name, created_at FROM tags ORDER BY key` |
| 关键词搜索 | 存活记录里 `body LIKE '%' || ? || '%' ESCAPE '\'` 或标签 `name LIKE ...`；按 `(day, created_at, id)` 键集分页，另取 `COUNT(*)` 作结果数 |
| 标签筛选 | `entry_tags` join `tags`，`key = ? OR key LIKE ? || '/%'`（父标签包含子标签），可与关键词组合 |
| 标签树（筛选与管理） | `tags` left join `entry_tags` / `entries`，分别统计存活条数与回收站条数 |
| 回收站 | `WHERE deleted_at IS NOT NULL ORDER BY deleted_at DESC` |
| 未导出增量天数 | `SELECT COUNT(DISTINCT day) FROM entries WHERE deleted_at IS NULL AND (created_at > ? OR updated_at > ?)` |

写入路径：

| 操作 | 事务内容 |
|---|---|
| 新建 Entry | insert `entries` + upsert `tags` + insert `entry_tags` + insert `attachments` |
| 编辑 Entry | update `entries.body/updated_at` + 重建该 Entry 的 `entry_tags` + 增删 `attachments` 行 |
| 勾选任务 | update `entries.body/updated_at`（标签与附件不动） |
| 重命名 / 合并标签 | 事务外规划父子级联与碰撞目标，批内 `UPDATE tags` 或 `INSERT OR IGNORE INTO entry_tags` + `DELETE FROM tags` |
| 删除 / 清理标签 | `DELETE FROM tags`（级联清理 `entry_tags`，保留全部记录与附件）；清理未使用标签仅删 0 引用的标签 |
| 删除 | update `entries.deleted_at` |
| 草稿 | insert/update `drafts.body`、`drafts.tags`、`drafts.updated_at` |
| 恢复 | update `entries.deleted_at = NULL` |
| 彻底删除 | delete `entries`；`entry_tags` 与 `attachments` 行随外键级联删除，磁盘文件保留 |
| 清理回收站 | delete `entries` where `deleted_at < ?`；同样只删行 |

每行的操作是**一个语句批**（MyGo SQLite 插件的事务模型不允许批内读，见 [conventions](./conventions.md#事务模型)）。标签关联不先查 `tag_id`：先用 `INSERT ... ON CONFLICT(key) DO NOTHING` 保证存在，再用 `INSERT INTO entry_tags SELECT ?, id FROM tags WHERE key = ?` 建立关联。所有 id 在 Go 侧生成。

## 搜索的升级路径

v1 使用 `LIKE '%关键词%'`。触发升级的明确条件（写进 [ADR-0004](./adr/0004-no-fulltext-index-in-v1.md)）：

- 存活 Entry 超过 10 万条，**或**
- 单次搜索实测超过 100ms。

升级时新增 `entries_fts` 虚拟表（FTS5 `trigram` 分词器，原生支持中文子串）与同步触发器，`entries` 表本身不变。注意：trigram 对**少于 3 个字符**的查询不走索引，中文两字词（"会议"）必须继续由 `LIKE` 兜底——这条限制届时不能忘。

## 与旧插件模型的差异

| 旧 | 新 | 说明 |
|---|---|---|
| 一天一个 Markdown 文件 | `entries` 行 | 文件系统不再是数据结构 |
| frontmatter 统计（`entry_count`、`dayline_*`） | 查询即得 | 不再需要维护冗余统计 |
| 隐藏 JSON 块存元数据 | 表字段 | 不再需要解析 |
| `type: checkin/note/image/audio/file/mixed` | 删除 | 由 `attachments.kind` 与正文是否为空推导，仅供展示 |
| `sourceContext`（指回笔记） | 删除 | Obsidian 专属概念 |
| `schemaVersion: 1` | `PRAGMA user_version` | 数据库迁移版本 |
| `tags: string[]` | `tags` + `entry_tags` | 可重命名、可统计 |
| 附件按日期命名 | 按 Attachment ID 命名 | 同一秒多条附件不再冲突 |
| 音频附件 | 无（降为 file） | 见 [ADR-0003](./adr/0003-no-audio-in-v1.md) |
| 删除条目不删附件 | 保留 | 行为相同 |
