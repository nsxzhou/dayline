---
status: accepted
---
# 0006. 跟随 MyGo 最新版演化，以视图测试作为回归网

Dayline 不锁死也绝不 fork `github.com/egoist/mygo`，而是跟随上游发布节奏，依靠无窗口 `ui.NewTester` 视图测试网与单向架构边界控住升级风险。

## Considered Options
- **锁定旧版本或内部 fork**：虽暂避破坏性更新，但会错失底层能力修复并背上无人维护分叉债。
- **受控跟随最新版本**（采用）：每次升级单独提交、全量跑通三层测试并走查亮暗色/IME/导出主链路（历史上 v0.3 element 存储、v0.5 输入时序、v0.8 `InputEvent.Code`、v1.0 保留模式信号引擎与 `style` 属性包均曾破坏性变更），再合入主干；v1.0 起同时以 `go tool mygo vet` 与 `Tester.Untracked`/`StaticEffects`/`OwnedWrites` 断言作为回归护栏。
