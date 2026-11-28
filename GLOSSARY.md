# Dayline

一个本地优先的个人记录 app。这个上下文描述的是"人们如何记录、如何回看"，而不是任何存储或界面实现。

## Language

**Library（库）**：
一个目录，包含一个 SQLite 数据库文件和附件目录。是备份、导出与迁移的单位。
_Avoid_: Vault, 仓库, 数据目录

**Entry（记录）**：
最小记录单位：一个时间点、一段 Markdown 正文、若干标签、若干附件。
_Avoid_: 条目, note, check-in, 卡片, item

**Day（日）**：
本地时区下的一个日历日。是 Entry 的分组与查询维度，不是独立实体，也不是文件。
_Avoid_: 日文件, day file, daily note, 日志

**Capture（速记）**：
创建一条 Entry 的动作与流程。v1 只有一个 Capture 入口。
_Avoid_: 打卡, check-in, 录入, 新建

**Composer（速记行）**：
在 **Host** 中执行 **Capture** 的写作控件，用于录入一段 **Entry** 的正文、**Tag** 与 **Attachment**。Composer 是控件，Capture 是动作与流程。
_Avoid_: 写作框, 输入框, note editor

**Tag（标签）**：
可层级（`work/project-a`）、可重命名、可合并的一等实体，通过 **Entry** 与 **Tag** 的关联挂载到记录上；删除标签只解除关联（含 **Recycle bin** 与 **Draft**），不删除任何 **Entry**。
_Avoid_: 分类, category, label, 目录

**Attachment（附件）**：
归属于某条 Entry 的文件。v1 只有 image 和 file 两种：image 是能直接显示在条目里的图片；当前打不开的图片格式按 file 处理。
_Avoid_: 媒体, 资源, 素材

**Timeline（时间线）**：
把 Entry 按 Day 倒序分组、组内按时间倒序排列的视图。
_Avoid_: 列表, feed, 动态

**Search（搜索）**：
按正文与标签显示名做关键词匹配，结果仍按 Day 分组显示在 Timeline 里。它回答"哪条记录提到过这个词"。
_Avoid_: 过滤, filter（当实际指 Tag filter 时）

**Tag filter（标签筛选）**：
只按一个 Tag 缩小 Timeline 的检索方式，可与 Search 组合。它回答"这个标签下有哪些记录"，不做关键词匹配。
_Avoid_: 标签搜索, 分类过滤

**Draft（草稿）**：
输入框中尚未提交为 Entry 的文本。跨启动保留。
_Avoid_: 临时记录, 未保存内容

**Export（导出）**：
把整个 **Library** 渲染成一组 Markdown 文件的单向操作，用于备份与阅读，永不回读。
_Avoid_: 同步, 保存, 备份（备份是目的之一，不是这个动作本身）

**Import（导入）**：
将历史 Obsidian Timeline 笔记一次性迁入 **Library** 的命令行入口，不建立持续同步，也不改变 **Export** 的单向语义。
_Avoid_: 同步, 双向兼容

**Recycle bin（回收站）**：
存放已软删除 Entry 的视图。Entry 在 30 天后才可被彻底清理，其附件文件永不随 Entry 删除。
_Avoid_: 垃圾桶, trash

**Edge rail（边缘书签）**：
常驻屏幕左缘或右缘（默认右缘，可拖拽调整位置）的极简入口，显示今天日期、状态点与快速 **Capture** 入口；悬停触发 **Edge preview**，点击打开 **Edge panel**。它本身不拿键盘。
_Avoid_: 侧栏, sidebar, 停靠栏

**Edge preview（悬停预览）**：
悬停 **Edge rail** 时出现的只读预览，完整显示今天全部 **Entry**（超出可视高度时可内滚动）；不拿键盘，移开消失。
_Avoid_: 弹出窗, tooltip

**Edge panel（边缘面板）**：
点击 **Edge rail** 打开的窄 **Host**，用于 **Capture** 与查看今天及顺手向下浏览近期 **Entry**；按日跳转、编辑、删除、**Search** 与整理留在主窗口。
_Avoid_: 侧边栏, 第二主窗口

**Pin（钉住）**：
让边缘面板不因点击外部而收起的状态；面板仍然拿键盘来写作。
_Avoid_: 固定窗口, 置顶

**Host（宿主）**：
承载同一套 Timeline 与 Composer 组件的窗口角色。主窗口是主宿主，边缘面板是边缘宿主；宿主不是两套界面。
_Avoid_: 容器, 页面
