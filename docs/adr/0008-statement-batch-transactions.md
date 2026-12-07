---
status: accepted
---
# 0008. SQLite 采用 MyGo 插件与预计算语句批事务

存储层直接使用 MyGo 预编译 SQLite 插件的 `DB.Transaction(ctx, []Statement)` 语句批模型，而不引入 `modernc.org/sqlite` + `database/sql`。

## Considered Options
- **`modernc.org/sqlite` + `*sql.Tx`**：支持事务内交错读取，但明显增加二进制体积且与框架自带原生引擎重复。
- **MyGo SQLite 语句批**（采用）：零 cgo 与重复依赖，事务内禁止读取，所有主键（UUIDv7）与写入语句在 Go 侧预计算，靠 `ON CONFLICT` + `INSERT ... SELECT` 原子完成标签与记录写入。

## Consequences
- `internal/store` 严禁向外泄漏 `sqlite.Rows`，所有列表查询必须分段分页；若未来必须换驱动，只替换 `store` 内部实现。
