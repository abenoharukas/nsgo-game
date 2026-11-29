# visualnovel 模板

`visualnovel` 模板是完整且确定性的示例项目，可用 `game new -template visualnovel` 复制，或从 `github.com/nsgo-dev/game/template/visualnovel` 初始化。

## 展示内容

- 固定步长游戏循环，以及项目支持的键盘、鼠标、触控和手柄输入。
- 可测试的规则模型和版本化 YAML 数据。
- 原生 HUD、保存数据，以及覆盖主要玩法循环的无头 `nsgotest` 测试。

## 修改位置

项目位于 `template/visualnovel/template`。从 `game.go` 和 README 开始，再编辑数据文件并运行 `go tool nsgo test ./...`。运行 `go tool nsgo dev` 可在修改代码时试玩。
