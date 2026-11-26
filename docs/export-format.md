# 导出格式

导出是 Dayline 的**唯一出口**：它把 SQLite 里的库渲染成一组普通 Markdown 文件，让数据在任何编辑器里都能读，让"删掉这个 app"成为一个不损失数据的选项。

导出是**单向**的。Dayline 永不读取自己导出的文件。

## 触发方式

- 菜单项：`File → Export Library…`
- 用户选择一个父目录，Dayline 在其下创建或重建 `Dayline Export/` 子目录。
- 该子目录由 Dayline 独占，导出时**整体清空重建**，因此不存在"陈旧文件残留"问题。
- 导出完成后在设置中记录 `last_export_at`，并在界面上显示"上次导出：3 天前"。
- v1 只有手动导出。不排期、不自动、不在退出时执行——隐式 I/O 只会让退出变慢且不可预测。

## 目录结构

```
Dayline Export/
├── 2026/
│   ├── 2026-11-20.md
│   ├── 2026-11-21.md
│   └── attachments/
│       └── 11/
│           └── 01936f2a-...png
└── 2025/
    └── ...
```

- 每天一个文件，放在年份目录下。
- 附件放在**同一年**的 `attachments/MM/` 下，因此所有相对链接都是同级的，路径短且稳定。
- 附件文件名沿用库内命名：`<attachment-id>_<原文件名>`，保证不同 Entry 的同名图片不会互相覆盖。

## 文件格式

````md
---
day: 2026-11-20
entries: 3
exported_at: 2026-11-20T22:41:07Z
---

## 08:15

Slept a bit less than usual, but energy is still decent.

Tags: #health #morning

## 09:40

把渲染层的虚拟化列表接完了，滚动不再掉帧。

Tags: #dayline #progress

## 21:02

![screenshot](attachments/11/01936f2a-7c1e-7a3b-9f02-4d8e1c5b7a10_screenshot.png)

[设计稿.pdf](attachments/11/01936f2b-2d4a-7c8e-a1b3-9e7f0c2d4b88_设计稿.pdf)

Tags: #design
````

规则：

- **逐行遵守**：一天一个 `# 级` 标题都不用，只有 `## HH:MM` 分节，避免与 Markdown 大纲工具冲突。
- 同一分钟内多条 Entry 会出现重复的 `## HH:MM` 标题。这是可接受的：导出是给人读的，不是给机器解析的。
- **没有隐藏元数据。** 不做 JSON 注释块、不做 frontmatter 数组。可读性优先。
- 正文原样输出，不做 Markdown 规范化。
- 标签写成一行 `Tags: #a #b`（层级标签写成 `#work/project-a`）。没有标签则不输出这一行。
- 图片用标准 Markdown 图片语法，文件用标准链接，均为相对路径。
- Entry 顺序为时间正序（早上在前），与 app 内的倒序时间线相反——翻看一天的记录时，从上往下读更自然。
- 已软删除的 Entry **不导出**。

## Frontmatter

只有三个键，都是给人看的：

| 键 | 含义 |
|---|---|
| `day` | 该文件对应的日期 |
| `entries` | 文件内 Entry 数量 |
| `exported_at` | 本次导出的时间（UTC） |

不写 `type`、`tags`、`aliases` 等任何会被 Obsidian 或其他工具自动索引的字段——导出的文件不应该假装成另一个系统的数据。

## 附件处理

- 附件文件被**复制**，不是硬链接或符号链接。导出目录必须能独立拷走。
- 文件缺失的附件：不复制，在正文位置写一行 `> ⚠️ 附件缺失：<原文件名>`，保证信息不静默丢失。
- `.cache/thumbs/` 不导出。
- 导出不修改库内任何数据。

## 幂等性

同一时刻对同一个库连续导出两次，产生逐字节相同的输出（`exported_at` 除外）。这条是导出正确性的基本检验手段，也是写测试时最容易验证的性质。

## 与 Obsidian 的关系

导出的文件**能被 Obsidian 打开**，标签行会被识别为 Markdown 标签，图片链接正常显示。但 Obsidian 不会把它识别为 Dayline 插件的日文件——没有隐藏 JSON 块，插件也读不懂。

这是有意为之：导出是为了脱离，不是为了回去。完整论证见 [ADR-0002](./adr/0002-sqlite-over-markdown.md)。
