---
status: accepted
---
# 0004. v1 不引入 FTS5 全文索引，使用 LIKE 子串扫描

**Search** 直接采用 `LIKE '%kw%'` 匹配正文与 **Tag** 显示名，不在 v1 引入 SQLite FTS5 虚拟表。

## Considered Options
- **FTS5 + `unicode61` / `trigram`**：前者对中文分词失效，后者对高频的两字中文查询不走索引，仍需额外自建回退。
- **直接 `LIKE` 扫描**（采用）：个人记录在数万条规模内延迟为毫秒级，零索引维护成本，且对任意中英文短词 100% 准确。

## Consequences
- 当单库存活 **Entry** 超过约 10 万条或实测搜索超过 100ms 时再引入 `entries_fts`，并必须继续保留 `LIKE` 作为短词查询回退路径。
