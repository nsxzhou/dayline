# Dayline

本地优先的 macOS 原生个人记录应用（Go + [MyGo](https://github.com/egoist/mygo) 原生 UI + SQLite）：随时记下一句话，按天回看；Markdown 仅作正文格式与单向导出，SQLite 为唯一真相源。

## 本地开发与验证

```sh
make dev                                           # 启动开发实例（默认先显示边缘入口）
make vet && make test-race                         # 运行静态检查、架构契约与三层竞态测试
make generate                                      # 更新 locales/*.json 后重新生成双语目录
go run ./devtools/seed -dir /tmp/dayline-fixture   # 生成示例库
make shots                                         # 无窗口渲染浅/深色校验截图
go run ./cmd/dayline --import-obsidian "<目录>"    # 一次性 CLI 导入历史 Obsidian Timeline
```

## 目录与文档约定

- `cmd/dayline/` — 进程入口、窗口管理与依赖装配
- `internal/` — 分层业务实现（`cmd/daylint` 与 `internal/archcheck` 负责静态规则、依赖 DAG 与数据库/文案契约守护）
- `locales/` — `en` / `zh-Hans` 双语词条（修改后跑 `make generate`）
- `devtools/` — 示例库、图标生成与无窗口截图工具
- [GLOSSARY.md](GLOSSARY.md) — 领域术语与禁用词（与 `daylint` 双向校验同步）
- [docs/adr/](docs/adr/) — 重大且难逆的架构决策记录（ADR）
- [AGENTS.md](AGENTS.md) — AI 协作入口与验证命令
