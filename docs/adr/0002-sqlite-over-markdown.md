# SQLite 是唯一真相源，放弃与 Obsidian 插件的数据兼容

Dayline 的全部数据存在一个 SQLite 数据库里；Markdown 是正文的格式与导出的格式，不再是存储格式。新 app 不读、也不写 Obsidian 插件留下的 `Timeline/*.md`。

## 考虑过的选项

- **与插件完全兼容**：同样的日文件、frontmatter、隐藏 JSON 块、`![[附件]]` 语法。零迁移成本，Obsidian 与 Dayline 可同时读写同一份数据，但也意味着永久继承"文件系统即数据结构"的所有限制。
- **自有 SQLite schema**：查询、索引、软删除、标签实体化、事务全部自由；代价是旧数据需要一次性迁移，且失去"任何编辑器都能读"的性质。
- **SQLite 作为可重建索引 + Markdown 作为真相源**：两头都要维护同步逻辑，是最难做对的一档。

## 决定

选自有 SQLite。做出这个取舍的原因是：插件的 Markdown 格式里有大量为宿主服务的结构（隐藏 JSON、wikilink、Bases 属性、Daily note 关联），它们对一个独立 app 是纯粹的负担；而"文件即数据"带来的可移植性，可以用**导出的 Markdown** 补回来。

## 后果

- 旧数据不会被自动继承。v1 从空库开始，迁移是一次性脚本，未来手工完成。
- 必须存在一个可信的出口：整库 Markdown 导出，见 [export-format.md](../export-format.md)。它不是可选功能，是这个决策的配套条件。
- 库必须是一个自包含的目录（`.db` + `attachments/`），否则"拷走整个库"就不成立。
- 放弃"把库放进任何同步盘"的可能，见 [risks.md](../risks.md#r4--把库放进-icloud--网络盘会损坏数据库)。
