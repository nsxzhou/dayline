---
status: accepted
---
# 0005. 标签作为独立实体建模，而非 Entry 上的字符串数组

**Tag** 独立存于 `tags` 表（保留归一化 `key` 与原大小写 `name`），并通过 `entry_tags` 关联到 **Entry**。

## Considered Options
- **JSON/文本数组冗余在 `entries` 行内**：标签改名或合并必须全表扫描改写正文或 JSON。
- **独立 `tags` 表 + 关联表**（采用）：重命名与合并直接落到单行更新，`LIKE 'work/%'` 天然支持层级过滤。
