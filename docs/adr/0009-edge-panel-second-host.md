# 边缘面板是时间线的第二个宿主

右缘书签、悬停预览和 340px 面板不是第二个界面，而是同一套时间线与速记组件的第二个宿主；面板只读与速记，编辑与整理留在主窗口。

## 背景

M1 只有主窗口（`cmd/dayline/main.go:88`，760×820）。右缘书签/预览/面板从 2026-11-21 起就画在 `.oil-ui/dayline-ui/edge-v2.html` 里，但一直没有实现，并且被 [R10](../risks.md#r10--边缘面板的常驻非-key-书签) 的「常驻非 key 书签」能力风险挡在 M3。

需要同时回答三件事：

1. **窗口怎么摆。** 右缘要常驻一条 36px 书签，悬停出只读预览，点击打开 340px 面板；书签和预览不能抢键盘，面板要拿键盘。
2. **面板里做什么。** 是复制一套完整界面，还是复用主窗口的时间线与速记。
3. **启动是什么。** 继续打开 760×820 主窗口，还是只出现书签。

可选的实现路线：

- **A. 一个常驻的普通窗口**，隐藏标题栏贴右边。它会在显示时激活 app、抢键盘，而且普通窗口不能在别的 app 的全屏 Space 上常驻。
- **B. `Panel` + `ShowInactive`（采用）。** MyGo 的 `WindowOptions.Panel` 创建非激活 `NSPanel`，自带所有 Space、全屏辅助、跳出 Dock 与窗口循环；`ShowInactive()` 显示时不成为 key，`Show()` 成为 key 但不激活 app。
- **C. 非焦点 `Flyout`。** 可以永久不拿键盘，但必须挂在 parent 或 tray 上、位置被夹在工作区里，不能自由贴边常驻。
- **D. Swift 原生模块。** 能做任意 NSWindow，但把 UI 撕成两种语言、两套签名与构建，v1 不值得。

## 能力验证（2026-11-27）

一次性的 `cmd/edge-spike`（验证后已删除）在内置屏 1470×956、WorkArea 1470×923 上实测：

| 项 | 结果 |
|---|---|
| 36px rail 贴右缘，`Panel + Hidden + Frameless + Transparent`，`ShowInactive` | 通过；在 Chrome 前台时可见，Chrome 保持菜单栏与键盘 |
| rail 的进入/离开 hover | 通过；`Element.Hovered()` 有事件 |
| 300px preview，`ShowInactive` | 通过；显示后 `previewFocus=false`，app 未被激活 |
| 点击 rail 打开 340px panel，`Show()` | 通过；panel 拿键盘，但前台 app 仍是 Chrome（System Events 与截图确认） |
| panel 失焦 | 通过；`OnBlur` 可收起 |
| ⌥D | `GlobalShortcut.Register("Alt+D")` 成功；合成按键未能在测试环境触发，需真实按键复核 |
| 托盘 | `NewTray` 成功，菜单栏出现图标 |
| 全屏 app 覆盖 | 框架文档与 `FullScreenAuxiliary` collection behavior 支持；本机单屏，未手工演练 |
| 多显示器 | `Screen.DisplayNearestPoint` + `WorkArea` 已有 API；本机只有一块屏，未实测 |

一个容易误判的点：panel 拿到键盘时，`mygo.App.IsActive()` 会读到 `true`，但前台 app 仍是原来的 Chrome。判断「有没有抢前台」要看系统前台 app，不能看这个 API。

结论：**B 路线成立，不需要 Swift 模块，也不需要退到自动隐藏。**

## 决定

- **rail、preview、panel 都是 `Panel` 窗口。** rail 常驻、`ShowInactive`；preview 悬停 150ms 后 `ShowInactive`，移开收起；panel 点击或 ⌥D 打开，`Show()` 拿键盘，Esc/失焦收起，钉住时失焦不收起。
- **v3 悬浮形态（2026-11-26 随 [ADR-0010](./0010-modern-minimalist-macos-ui.md) 更新）。** rail 收敛为 `36×124` 极简短胶囊（圆角 18）；preview 宽 `300px`、高度随今日条目数自适应（圆角 14）；panel 宽 `340px`（圆角 16）。三者统一离屏幕右缘留 `12px` 呼吸间距并开启原生系统阴影（`DisableShadow: false`）。
- **面板是第二个宿主，不是第二套实现。** 面板复用 `headerRow`、`entryRow`、`composerBlock`、`metaRow` 与 Markdown 渲染；几何换成面板档（左安全边距 16、时间槽 38、动态微脊线 64、正文 76 宽 248、正文 `13.5px / 1.55`）。
- **面板只读 + 速记。** 点行打开主窗口并定位到该条；编辑、删除、搜索、回收站、设置留在主窗口。速记的 `ComposerState`（正文、标签、待提交附件）两个宿主共享，提交后一起刷新。
- **启动只出现书签。** 保留 Dock 图标；主窗口按需创建；关主窗口只是隐藏，不退出；托盘菜单与 Dock 激活都能打开主窗口。
- **⌥D 切换面板。** 注册失败（被别的 app 占用）时在托盘提示，不弹窗、不阻塞启动。
- **贴边是浮层，不是保留屏幕空间。** macOS 没有 app-bar API；面板浮在其他窗口上，不会把别的 app 的窗口挤窄。
- **退路是自动隐藏，不是 Swift。** 若后续 macOS 版本让 rail 的 hover 或点击失效，退到 6px 边缘 + 中央把手 + 快捷键唤起；仍不引入原生模块。

## 后果

- 主窗口与面板的视图代码保持一份；新增面板状态时必须同时检查主窗口的对应状态，反之亦然。
- 两个宿主各有自己的滚动位置、列表状态与渲染缓存；共享的只有数据、草稿与用例。跨窗口同步靠 `app.Post` 广播，不靠共享 `ui.List`。
- 面板拿键盘但不激活 app，是 macOS 的 nonactivating panel 行为；不要用 `App.IsActive()` 判断是否抢了前台。
- 面板贴边悬浮，用户拖动其他 app 的窗口到右缘时会被遮住；这是产品接受的边界，不是 bug。
- 书签、预览、面板的窗口层级由 MyGo 固定，不能逐窗口调 level/collection behavior；需要更细的控制时只能走 `NativeHandle` 的 FFI 逃生口，v1 不做。
- 验证结论写回 [ui-design.md](../ui-design.md) §13.2、[risks.md](../risks.md#r10--边缘面板的常驻非-key-书签) 与 [roadmap.md](../roadmap.md#m3--随叫随记)。
