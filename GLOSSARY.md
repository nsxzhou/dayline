# Dayline

一个本地优先的个人记录应用，描述人们如何记录与按天回看，独立于具体存储或界面实现。

## Language

**Library（库）**：
包含单个 SQLite 数据库与附件目录的本地自包含根目录，也是备份、导出与迁移的最小单位（区别于系统设置所在的用户数据目录）。
_Avoid_: Vault, Repository

**Entry（记录）**：
最小记录单位：一个时间点（UTC 创建时间 + 本地 `Day` 与偏移）、一段 Markdown 正文、若干 **Tag** 与 **Attachment**（代码与领域层一律用 `Entry`，不用 `Note`/`Item`）。
_Avoid_: Note, Check-in, Item

**Day（日）**：
写入时按本地时区计算并固化的 `YYYY-MM-DD` 日历日，仅作 **Entry** 的分组与查询维度，不是独立实体或文件。
_Avoid_: Day file, Daily note

**Capture（速记）**：
在 **Host** 中通过 **Composer** 创建一条 **Entry** 的完整动作与流程。

**Composer（速记行）**：
在 **Host** 中执行 **Capture** 的写作控件，用于录入 **Entry** 正文、**Tag** 与 **Attachment**。
_Avoid_: Editor box, Input box, Note editor

**Tag（标签）**：
支持层级（`work/project-a`）、重命名与合并的一等实体；删除标签只解除与 **Entry** 的关联，不删记录本身（界面无障碍属性仍沿用框架 `Label`，业务域禁用别名）。
_Avoid_: Category, Label

**Attachment（附件）**：
归属于 **Entry** 的本地文件，v1 仅分 `image`（可解码内联展示）与 `file`（含 HEIC 等降级为文件卡片）两种形态。
_Avoid_: Media, Asset

**Timeline（时间线）**：
将 **Entry** 按 **Day** 倒序分组、组内按时间倒序排列的主阅读视图（注意 `view` 内不得新建名为 `timeline` 的包以避开框架 `ui.Timeline`）。
_Avoid_: Feed

**Search（搜索）**：
按正文与 **Tag** 显示名做关键词子串匹配，结果仍按 **Day** 分组返回；可与 **Tag filter** 组合。

**Tag filter（标签筛选）**：
仅按单个 **Tag**（含子标签）缩小 **Timeline** 范围的筛选条件。

**Draft（草稿）**：
**Composer** 中尚未提交为 **Entry** 的正文与标签状态，跨启动持久化恢复。

**Export（导出）**：
将整个 **Library** 单向渲染为按年/日组织的 Markdown 与附件副本，永不回读。

**Import（导入）**：
通过 CLI 将历史 Obsidian Timeline 笔记一次性幂等迁入 **Library** 的入口，不建立持续同步。

**Recycle bin（回收站）**：
存放已软删除 **Entry** 的视图；到期清理仅删数据库行，附件文件永不随记录删除（界面称“回收站”，代码与查询语义沿用 `Trash` / `InTrash` / `deleted_at`）。
_Avoid_: Garbage

**Edge rail（边缘书签）**：
常驻屏幕左/右缘的极简入口，悬停唤起 **Edge preview**、点击打开 **Edge panel**，自身不获取键盘焦点。
_Avoid_: Sidebar

**Edge preview（悬停预览）**：
悬停 **Edge rail** 时显示的只读今日 **Entry** 预览卡，不抢占键盘焦点，移开即收起。

**Edge panel（边缘面板）**：
点击 **Edge rail** 或快捷键呼出的窄 **Host**，用于 **Capture** 与快速浏览近期 **Entry**；编辑、删除与整理保留在主窗口。

**Pin（钉住）**：
令 **Edge panel** 在点击外部时不自动收起的状态，同时保留写作输入能力。

**Host（宿主）**：
承载同一套 **Timeline** 与 **Composer** 组件的窗口角色（主窗口为主宿主，边缘面板为边缘宿主），共享状态与用例而非两套界面。
_Avoid_: Container
