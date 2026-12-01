# phyllii-server

一期后端仓库：Go 1.22 + Kratos v2。

## 当前范围

- `app/user/`：用户服务，按 Kratos `cmd -> service -> biz -> data` 分层。
- `app/gateway/ws-gateway/`：WebSocket 长连接网关骨架。
- `app/gateway/http-bff/`：HTTP BFF 反向代理骨架。
- `api/user/v1/`、`api/im/v1/`：一期 Proto 契约占位。
- `deploy/`：MySQL、Redis、Kafka、PostgreSQL + pgvector、MinIO 的本地编排。

GORM、Casbin、OpenTelemetry/Jaeger、Prometheus/Grafana 与 Docker 沙箱仅记录在规划中，暂不接入业务。

## 启动

```sh
go run ./app/user/cmd
go run ./app/gateway/ws-gateway/cmd
go run ./app/gateway/http-bff/cmd
docker compose -f deploy/docker-compose.yml up -d
```
