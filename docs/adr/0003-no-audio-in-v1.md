---
status: accepted
---
# 0003. v1 不支持音频录制与内联播放

v1 仅支持 `image` 与 `file` 两类 **Attachment**，不提供录音按钮或音频播放器，拖入音频一律按普通 `file` 保存。

## Considered Options
- **自建 Swift native module 封装 AVFoundation 或嵌入 webview**：引入多语言签名复杂度或破坏纯 native 架构。
- **v1 聚焦文字与图片记录**（采用）：在数据模型保留 `kind` 与 `mime` 扩展位，待后续确实需要时再独立评估原生扩展。
