# Dayline

一个本地优先的个人记录 app：随时记下一句话，按天回看。

macOS 优先，使用 [MyGo](https://github.com/egoist/mygo) 的 native Go UI 构建。

## 当前状态

**M1 · S10 已完成（2026-11-26）。** 现在可以速记、回看并整理：主窗口有今天的日期头、「现在」刻度与速记行（收起/展开、`⌘N` / `⌘↩` / `Esc`、草稿自动保存与重启恢复、提交失败内联重试）；条目正文按 CommonMark + GFM 渲染，任务可勾选回写、链接交给系统浏览器、长正文折到 6 行；条目可选中、悬停出 `···`、右键菜单编辑 / 复制 / 删除，就地编辑正文，软删除后 5 秒内可撤销或按 `⌘Z`；时间线按 `(day, created_at, id)` 键集分页，滚到接近底部自动加载更早的记录；写作行与编辑器有独立标签行，支持补全、新建、删除与层级展示，草稿正文和标签一起恢复；回形针或拖入把图片与文件先落盘再提交，托盘可增删，条目里单图、两列网格、文件卡片与图片预览层齐备，缺失和解码失败有降级态，HEIC 等不可解码格式按文件卡片处理。44px 顶栏、关键词搜索（正文与标签、150ms 防抖、按天分组、命中摘要）与单标签筛选（父标签含子标签）已接上，界面文案在 `locales/` 的中英目录里并跟随系统语言。回收站可按删除日回看、恢复、彻底删除与清理超过 30 天的条目，附件文件始终保留。设置窗口可切换语言与 24/12 小时、查看/更换库位置、导出整库；导出有进度与取消，成功后记录上次导出时间。12/24 小时制随语言本地化，操作失败有可重试的就地错误条，分页超过 150ms 显示小 spinner；M1 代码完成，接下来是一周日常使用验收。

**M3 · 边缘面板与 v3 视觉重构已落地（2026-11-27）。** 界面整体升级为 **v3 现代极简 / macOS 原生精致感**（见 [ADR-0010](./docs/adr/0010-modern-minimalist-macos-ui.md)）：98% 纯净中性黑白灰 + 2% 跟随 macOS 系统 Accent 的克制状态点；去掉复古暖纸、实心红印章与常驻粗红线，改用纯排版日期头、**动态微脊线**（同一天 ≥2 条记录时才显现极淡 1px 连接脉络）、`10px` 圆角**静谧轻输入卡**、微灰圆角小标签与轻盈的 `Dayline` 顶栏；主窗口正文收精至 `15px / 1.6`，边缘面板 `13.5px / 1.55` 并留足左侧 `16px` 安全边距。

右缘入口收敛为 `36×124` **极简短胶囊**（今日纯排版日期 + `6px` 状态点 + `24px` 圆形 `+` 钮）；悬停出 `300px` **自适应高度预览卡**，`⌥D`、托盘或点击展开 `340px` 悬浮面板，三者统一离右缘 `12px` 呼吸间距并开启原生系统轻阴影。面板用非激活 NSPanel（`Panel + ShowInactive`），显示与点击都不会把前台 app 切走；面板只读 + 速记，点行打开主窗口并定位。主窗口按需创建，关窗只是收起，Dock 与托盘可再次打开。能力验证与取舍见 [ADR-0009](./docs/adr/0009-edge-panel-second-host.md)。

无窗口渲染截图可由 `devtools/shots` 生成（`docs/assets/m2-*.png`、`m3-*.png` 为 v2 评审期存档）。仍未做：六处动效的完整实现、面板与主窗口的实时联动（目前打开面板时重取一页）、全屏与多屏真机走查。

```sh
go tool mygo dev                                    # 开发运行：启动只出右缘短胶囊
go test ./...                                       # 三层测试，无需窗口
go run ./devtools/seed -dir /tmp/dayline-fixture    # 生成示例库
DAYLINE_CONFIG=/tmp/dayline-fixture/config.json go tool mygo dev
go run ./devtools/shots -out /tmp/dayline-shots     # 无窗口渲染浅/深色截图
```

## 文档索引

| 文档 | 内容 |
|---|---|
| [GLOSSARY.md](./GLOSSARY.md) | 领域词汇表。所有文档与代码都以此为准 |
| [docs/PRD.md](./docs/PRD.md) | 产品定位、核心场景、v1 范围、明确不做的清单 |
| [docs/architecture.md](./docs/architecture.md) | 技术栈、包分层、数据流、耐久性不变式 |
| [docs/data-model.md](./docs/data-model.md) | SQLite schema、迁移机制、查询模式 |
| [docs/export-format.md](./docs/export-format.md) | Markdown 导出的目录结构与文件格式 |
| [docs/roadmap.md](./docs/roadmap.md) | S0 能力验证、M0–M4 里程碑与验收标准 |
| [docs/implementation-plan.md](./docs/implementation-plan.md) | 从零代码到 M1 的步骤、门槛与首次动手清单 |
| [docs/conventions.md](./docs/conventions.md) | 分层边界、迁移写法、视图测试、资源纪律、升级流程 |
| [docs/risks.md](./docs/risks.md) | 已知风险与缓解措施 |
| [docs/ui-design.md](./docs/ui-design.md) | UI 设计说明（v3 现代极简 / macOS 原生）：布局、视觉语言、状态、交互与无障碍约定 |
| [docs/adr/](./docs/adr/) | 架构决策记录 |

## 快速理解这个项目

1. 它是从 Obsidian 插件 `dayline` 独立出来的，但**不兼容**插件的 Markdown 存储格式（见 [ADR-0002](./docs/adr/0002-sqlite-over-markdown.md)）。
2. 数据存在一个 SQLite 文件里，Markdown 是正文格式和导出格式，不是存储格式。
3. v1 没有音频、没有云同步、没有导入器。
4. 界面用 Go 直接绘制，没有 HTML/CSS/JavaScript（见 [ADR-0001](./docs/adr/0001-native-go-ui.md)）。
