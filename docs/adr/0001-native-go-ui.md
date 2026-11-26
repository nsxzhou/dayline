# 界面使用 MyGo native Go UI，不使用 web 前端

Dayline 的界面由 Go 直接绘制（`github.com/egoist/mygo/ui`），整个应用没有 webview、没有 HTML/CSS/JavaScript、没有前后端之间的 IPC 与类型生成。

## 考虑过的选项

- **web 前端**：MyGo 支持 React + Vite 跑在 WKWebView 里，能直接复用 Obsidian 插件已有的 React 组件，Markdown 渲染、音频录制、图片预览都有现成生态。移植速度最快。
- **native Go UI**：单语言、单模型、编译期强制分层、视图是不开窗口就能测的纯函数、无 webview 辅助进程。代价是界面组件、Markdown 之外的一切视觉、音频录制都要自己处理。

## 决定

选 native。目标不是"最快搬过来"，而是"从零写一个 Go 应用，并且长期可维护"。web 前端会让领域模型不得不在 Go 与 TypeScript 之间复制一份，分层靠约定而非编译器，视图测试需要模拟运行时；这些成本随项目寿命增长，而 native 的组件成本是一次性的。

选择前的审计确认了关键能力已经具备：CommonMark + GFM 的 Markdown 渲染器（`ui/markdown`）、带 IME 的多行输入（`ui.TextArea`）、带吸顶分组标题的虚拟化列表（`ui.List` + `ListState.Header`）、本地图片解码与缩放、从 Finder 拖入文件、菜单栏/托盘/全局快捷键/非激活面板、无障碍角色体系、以及无需开窗口的视图测试器（`ui.NewTester`）。

## 后果

- 音频录制不可用（MyGo 没有麦克风采集 API），直接导致 v1 不做音频，见 [ADR-0003](./0003-no-audio-in-v1.md)。
- 视觉需要从零设计，单独立项，见 [ui-design.md](../ui-design.md)。
- 所有界面逻辑依赖一个 0.x 的框架，见 [ADR-0006](./0006-ride-the-framework.md)。
