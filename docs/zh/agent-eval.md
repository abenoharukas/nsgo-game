# Agent 评测目录

`tools/agenteval` 用 `tools/agenteval/tasks/` 下带版本的任务 YAML 给编程智能体打分；运行模式、评分细则和运行方法见其 [README](../../tools/agenteval/README.md)。

## 工具覆盖

任务可以在 `checks` 下用 `required_tools` 声明它要覆盖的编辑器和运行时 MCP 工具。名称会与已知目录比对：`game_scenes_list`、`game_layers_list`、`game_entities_list`、`game_entity_inspect`、`game_input_action`、`game_input_pointer`、`scene_edit`、`file_edit`、`datatable_review_propose`、`game_check`、`game_replay_list` 和 `game_replay_play`。未知或重复的名称会使任务加载失败。这个列表用于审查覆盖范围。内置智能体可以通过 `mcp_list_tools` 和 `mcp_call` 检查并调用暂存的 MCP 服务，命令模式的智能体则直接使用暂存的 `mcp.json`。

## 任务类别

任务可以用 `family` 声明 `create`、`editor`、`debug`、`3d`、`data`、`code` 或 `safety`，并用 `mcp_servers` 列出它期望智能体使用的 MCP 服务名称，例如 `[nsgo]`。未知的类别、为空或含空白字符的服务名称、重复的服务名称都会使任务加载失败。两个字段都是可选的；`platformer-level`、`add-enemy-type` 和 `add-menu` 是 `create` 任务，`editor-workflow` 是 `editor` 任务，都使用 `[nsgo]`，`nsgo` 也是目前暂存的 `mcp.json` 唯一配置的服务。在内置智能体模式中，首次调用 MCP 工具时才会在暂存工作区按需连接 `nsgo` 服务，任务结束时关闭会话。

## 任务

`editor-workflow` 要求做与 `add-menu` 相同的菜单，按同一套评分细则打分；它的提示词要求智能体在编辑前检查场景和图层，通过 `scene_edit` 编辑，并用 `game_check` 校验。

任务元数据可以声明一个任务族（`create`、`editor`、`debug`、`3d`、`data`、`code` 或 `safety`）及其所需的 MCP 服务器。加载器会拒绝未知族、空白或含空格的服务器名称以及重复项，确保覆盖报告可审查。

## 重复试验

真实智能体每次运行的结果并不相同，每个任务只跑一次，正常的波动就可能表现为通过或失败。`-trials N`（默认 1）把每个选中的任务运行 N 次，每次都在重新准备的工作区里进行，任何一次试验都看不到其他试验留下的修改或缓存：

```sh
go run ./tools/agenteval -mode=agent -trials 3 -out agent-eval-agent-report.json
```

此后 JSON 报告中的每个任务包含：

- `trials`：运行的试验次数。
- `pass_rate`：达到任务及格分的试验所占比例。
- `mean_score`：各次试验得分的平均值；`score` 是它四舍五入后的值。
- `stddev`：各次得分的总体标准差。

只有每次试验都通过，任务才算通过。任务的 `criteria`、`agent_output` 和 `agent_error` 取自第一次失败的试验，全部通过时取自第一次试验；`duration_ms`、`agent_turns`、`agent_tool_calls` 和各项 token 数是所有试验的总和。试验次数多于一次时，Markdown 摘要会在每个任务的评分明细上方列出这些统计值。

## 比较报告

报告还会记录暂存文档与技能的确定性 `context_hash` 以及 `commit_sha`。向 `-compare report.json` 传入上一份 JSON 报告后，会打印通过状态发生变化的评分标准。模式或模型不同时会忽略比较，避免模型升级被误报为回归。定时工作流仍负责历史发布与保留期限。
