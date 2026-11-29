# 游戏标签

`pkg/tags` 提供版本化 YAML 注册表、层级标签、引用计数容器以及 all/any/none 查询。父标签会匹配其子标签。

```yaml
version: 1
tags:
  - name: status
    description: broad state
  - name: status.debuff.stun
  - name: weapon.fire
```

`Parse` 与 `Encode` 会拒绝未知字段、重复或格式错误的名称、不支持的版本和尾随 YAML 文档，`Parse` 以带行号与字段的 `loaderr` 错误报告这些问题。`Registry.Resolve` 将已声明名称转换为内部化的 `Tag`；`Container.Add` 与 `Remove` 为独立授予维护引用计数，`Has` 包含子标签，`HasExact` 只检查被直接授予的标签。`ParseQueryNames` 读取可嵌套的 `all`、`any`、`none`、`allOf`、`anyOf` 与 `noneOf` 谓词。加载时解析名称一次，之后可在游戏循环中无分配地调用 `Query.Match`。

现有 inventory、cards 和 AI 的字符串字段仍保持兼容。注册表包暂未让 `game check` 扫描所有既有 YAML 格式，也暂未提供跨文件标签重命名。
