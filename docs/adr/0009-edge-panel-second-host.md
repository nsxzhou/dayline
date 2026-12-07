---
status: accepted
---
# 0009. 边缘面板作为时间线的第二个宿主

屏幕边缘常驻的 **Edge rail**、悬停 **Edge preview** 与 **Edge panel** 是同一套 **Timeline** 与 **Composer** 的第二个 **Host**，均使用 MyGo 非激活 `Panel` 实现：书签与预览 `ShowInactive` 不抢键盘，面板 `Show` 拿键盘但不激活前台应用，所有编辑与整理操作留在主窗口。

## Considered Options
- **普通无框窗口或 Swift 原生扩展**：前者抢夺前台焦点且无法覆盖全屏应用空间，后者割裂纯 Go 技术栈与签名流程。
- **多 `Panel` 共享视图与用例层**（采用）：主窗口与边缘面板各自持有独立列表/滚动状态，通过应用事件同步数据与草稿，启动仅亮起边缘入口，主窗口按需创建且关闭即静默销毁。
