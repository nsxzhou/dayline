---
status: accepted
---
# 0002. SQLite 是唯一真相源，放弃与 Obsidian 插件的数据兼容

Dayline 将全部数据存储在独立 **Library** 的 SQLite 数据库中；Markdown 仅作为正文格式与单向 **Export** 格式，不直接读写旧插件的 `Timeline/*.md`。

## Considered Options
- **继续读写 Obsidian Vault Markdown**：零迁移但永久受制于隐藏 JSON 块、wikilink 与文件系统检索瓶颈。
- **自有 SQLite Schema + 单向 Markdown 导出**（采用）：获得完整索引、软删除、标签实体化与原子事务能力，同时靠整库导出与一次性 CLI `--import-obsidian` 保留数据自由。

## Consequences
- 数据库 WAL 附属文件要求 **Library** 必须位于同一本地磁盘，严禁放进 iCloud Drive 等可能乱序同步的目录。
