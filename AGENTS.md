# AGENTS.md

- 仓库为纯 Go 桌面应用（`github.com/nsxzhou/dayline`，基于 `MyGo` 原生 UI + SQLite）；入口在 `cmd/dayline`，核心分层在 `internal/`，双语资源在 `locales/`。
- **按需查阅文档（禁止日常全量通读）**：新增/变更业务概念时查阅 [GLOSSARY.md](GLOSSARY.md)；涉及跨模块或难逆架构取舍时查阅 [docs/adr/](docs/adr/)。
- **需求对齐与防膨胀**：需求边界不清时先用 `/grill-with-docs` 澄清；单次任务 Spec 放在会话 Plan 或本地忽略目录 `specs/`（交付后不入 `docs/`）。可机械检查的约束优先沉淀到 `cmd/daylint`、`internal/archcheck` 或测试，严禁写回散文细则。
- **本地化改动**：修改 `locales/*.json` 后必须同步两套语言并运行 `make generate`。
- 修改后运行：`make vet`、`make test-race`。
