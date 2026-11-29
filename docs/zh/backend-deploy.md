# 后端部署

生产环境中的 `accountsd`、`cloudsaved` 和 `leaderboardd` 使用 Postgres。SQLite 适用于开发、测试和带持久卷的单节点部署，并需要自行备份。内存存储仅用于测试。

使用一个 Postgres 集群，为每个服务配置独立 schema 或数据库，明确设置 `*_POSTGRES_DSN`，在边缘代理终止 TLS，在 HTTP 处理器前配置限流，使用 `accountsd genkey` 生成并共享密钥材料，并为每个守护进程配置健康检查。将 `cloudsaved` 和 `leaderboardd` 放在不同端口并置于代理后。

使用 `pg_dump` 或托管快照备份 Postgres，并演练恢复。滚动部署只执行向前的 schema 升级。SQLite 的 WAL 文件必须与数据库文件一起备份，持久卷必须独立于容器生命周期。单个 SQLite 进程不能提供副本或故障转移。
