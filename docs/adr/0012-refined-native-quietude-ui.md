---
status: accepted
---
# 0012. 静谧精工原生视觉体系与全宿主统一单轴（v4）

取代 [ADR-0010](0010-modern-minimalist-macos-ui.md)：延续 98% 纯净中性灰阶与 ≤2% 系统 Accent，以及「由外向内克制演进」原则，将视觉系统升级为「以面代框（Surfaces over Borders）」与全宿主统一单轴时间线：

1. **全宿主统一单轴与无遮挡操作胶囊**：主窗（宽/窄）与贴边窗（Edge panel / preview）统一采用「左侧 `tnum` 等宽时间槽 | 动态脊线与圆点 | 右侧正文列」单轴排布；编辑与更多操作收进右上角悬浮轻量胶囊，并在正文列为操作胶囊保留安全右侧留白，避免遮挡首行正文。
2. **以面代框与微动效分层**：全部色彩、投影与渐变遮罩收敛在 [`internal/view/theme.go`](../../internal/view/theme.go)，通过多级灰阶面块、柔化投影与暗色 1px 顶部内高光替代重描边；吸顶日期头下方使用线性渐变遮罩替代双重硬线；全局启用精细滚动条、统一样式 Tooltip 与轻量化 `ToastViewportBase`，并规范悬停、弹层与弹窗动效时序。
3. **Edge 窗原生 Vibrancy 与无障碍回退**：贴边书签、预览与面板启用 `VibrancyPopover` / `VibrancySidebar`，通过 `applyVibrancyRoot` 与 `vibrancyBg` 在原生毛玻璃、系统「减弱透明度（Reduce Transparency）」与无头测试环境下自适应切换。
