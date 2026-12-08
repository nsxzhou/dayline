---
status: accepted
---
# 0011. 保留模式信号严格收口在 view 层

MyGo 1.0 将原生 UI 转为单次挂载的保留模式与 Signal 响应式图；官方示例通常把 `*ui.Signal` 直接放在应用模型结构体上，但 Dayline 将全部 Signal 与 Memo 严格限制在 `internal/view` 内部，`internal/app` 保持零 UI 依赖，`cmd/dayline` 仅在主线程回调里通过 `view.State` / `view.SettingsState` 的方法更新信号。

## Considered Options
- **把 `*ui.Signal` 放入 `internal/app` 或暴露给 `cmd/dayline`**：减少一层方法转发，但会让核心用例层强绑定 MyGo UI 运行时与单线程信号图，破坏 `internal/archcheck` 的单向架构边界与纯 Go 单测能力。
- **Signal 封装在 `internal/view` 内、以方法桥接 `cmd/dayline`**（采用）：保持 `model`/`store`/`library`/`app` 彻底独立于 UI 框架，由 `internal/archcheck` 禁止上层之外的任何包导入 `mygo/ui` 或 `mygo/style`。

## Consequences
- `cmd/dayline` 中的宿主异步回调与菜单动作不可直接修改 `State` 字段或靠空闭包 `win.Update(func(){})` 刷帧，必须经 `Update`/`RunOnMain` 调用 `view` 暴露的突变方法写入信号。
