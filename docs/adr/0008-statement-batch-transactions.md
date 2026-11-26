# SQLite 用 MyGo 插件，事务是语句批

Dayline 的存储用 MyGo 自带的 SQLite 插件；它的事务是「预先算好的语句列表」，不是 `database/sql` 的事务对象。

## 背景

MyGo v0.10.0 的 SQLite 插件在桌面端交付预编译的原生库（Zig 编译，随依赖下载），应用构建不需要 cgo、C 编译器或本地 Zig。它的 Go API 只有四个入口：

- `sqlite.Open`：打开连接；
- `DB.Execute`：恰好一条语句，拒绝事务控制、`ATTACH`、`VACUUM INTO`；
- `DB.Query`：返回 `Columns` 与 `Values [][]any`，一次取完；
- `DB.Transaction(ctx, []Statement)`：`BEGIN IMMEDIATE`，按列表执行，任一失败整体回滚。

**事务内不能读。** 没有 `*sql.Tx`，也没有 `database/sql` 驱动。

考虑过的选项：

- **`modernc.org/sqlite` + `database/sql`**：事务可读、生态熟悉、迁移函数可以拿到 `*sql.Tx`；代价是纯 Go 实现体积大、速度慢，并与框架已经交付的原生库重复。
- **MyGo 插件 + 语句批**：与框架一致、无 cgo、已被框架自身的测试覆盖；代价是写入要按「先算好语句」组织。
- **自建一层伪 Tx**：在批里塞读语句，等于重实现一个事务管理器，复杂度最高。

## 决定

用插件，接受语句批模型。S0 实测（2026-11-26）确认 WAL、`foreign_keys`、`synchronous`、失败回滚、事务内 `user_version`、批内 `INSERT ... SELECT` 全部可用，耗时约 6 秒——远低于 30 分钟的切换门槛。

## 后果

- **迁移是 `[]Migration{Version, Statements []string}`**，不是函数；`user_version` 在同一批末尾写回。
- **写入不再「先查 id 再插」**：标签用 `INSERT ... ON CONFLICT(key) DO NOTHING` + `INSERT INTO entry_tags SELECT ?, id FROM tags WHERE key = ?`；Entry 与 Attachment 的 id 全在 Go 侧生成。
- **查询一次返回全部行**：列表必须 `LIMIT` 分页，导出按年分批，不把整库装进内存。
- `store` 只暴露值类型与接口，换驱动不穿透这一层。切换门槛仍写在 [implementation-plan](../implementation-plan.md)：30 分钟内打不通就换 `modernc.org/sqlite`，并新增一条 ADR 推翻本决定。
- 本决定可被推翻，但要同时改 [conventions](../conventions.md#事务模型)、[data-model](../data-model.md) 的写入路径与实施计划，不让文档和代码分叉。
