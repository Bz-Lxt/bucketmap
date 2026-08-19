# bucketmap

本机持久化的一致性哈希桶服务。`docker compose up --build -d` 后访问 http://127.0.0.1:18128/ 。

- 一致性哈希：节点按权重在虚拟环上分布多个槽位，键顺时针落到最近节点。
- 持久化：节点与键的归属落 SQLite（WAL 模式），动作另写一份应用层预写日志 `journal.wal`，重启重放恢复最后一次成功提交。
- 时钟：默认 Asia/Shanghai，可注入。
- HTTP：`/health`、`/v1/nodes`、`/v1/locate`、`/v1/migrate`、`/`（embed 运维页）。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

宿主端口写死 18128。数据落在容器 `/data` 的 `bucket.sqlite`、`journal.wal` 与 `segments/`。
