---
status: accepted
---
# 0001. 界面使用 MyGo native Go UI，不使用 web 前端

Dayline 的界面由 `github.com/egoist/mygo/ui` 原生绘制，不嵌入 WKWebView，无 HTML/CSS/JS 与前后端 IPC/类型复制开销。

## Considered Options
- **React + Vite 运行在 MyGo webview**：可复用旧插件组件与浏览器生态，但会把领域模型拆成 Go 与 TypeScript 两份，并丢失编译器级分层与轻量同步测试。
- **MyGo native Go UI**（采用）：单语言单模型，编译期强制分层，`view` 为单次挂载的信号驱动保留视图（v1.0 起由立即模式纯函数演进至此，信号封装见 [ADR-0011](0011-retained-signals-confined-to-view.md)），并通过 `ui.NewTester` 实现无窗口测试。

## Consequences
- 音频采集因缺乏 native API 在 v1 舍弃（见 [ADR-0003](0003-no-audio-in-v1.md)）；框架版本跟随与回归网依赖见 [ADR-0006](0006-ride-the-framework.md)。
