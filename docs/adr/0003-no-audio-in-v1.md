# v1 不支持音频，包括录音与内联播放

Dayline 的附件只有图片与文件两种。没有录音按钮，没有音频播放器，拖入的音频文件按普通文件处理。

## 背景

Obsidian 插件支持录音（浏览器 `MediaRecorder`）和音频附件。独立成 app 后，这个能力直接消失了：MyGo 的 native 模式**没有麦克风采集 API**，`permissionflow` 插件只负责检查与申请权限，不做采集。可行的替代只有两条——写 Swift native module 包 AVFoundation（MyGo 明确标注 native modules 为实验性），或在 native 窗口里嵌一个 webview 用 `MediaRecorder`（与"纯 native"的前提冲突，且这条链路未经官方演示）。

## 决定

v1 不做音频。产品定位是"记下一句话"，语音备忘是另一种输入方式，不是这个产品的核心。为了它引入实验性 API 或第二套技术栈，会把整个 v1 的风险抬高一档。

## 后果

- 迁移旧数据时，语音附件会被当作普通文件保留，不会丢失，但不可在应用内播放。
- 数据模型保留 `attachments.mime`，将来增加音频类型不需要改表结构。
- M4 需要重新评估是否仍然需要语音。届时若需要，选 Swift native module 而不是 webview，并接受实验性 API 的风险。
