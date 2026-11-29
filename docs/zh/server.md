
## 经过认证的实时检查

`pkg/online/inspect` 提供只读管理 HTTP 契约，用于查看比赛、房间、对等端和运行时快照。挂载前配置 `Authorize`。默认不提供 pprof 路由，只有 `EnablePprof` 为 true 时才挂载，确保玩家端监听器不暴露性能分析。
