# 课程任务说明

## 课程目标

你将从 Go 工程结构开始，逐步实现一个高性能微服务 IM 系统的核心模块。当前项目包含 Gin HTTP 网关、PostgreSQL store、React 工作台、WebSocket 实时层、outbox worker，以及后续 gRPC 微服务演进。

## Task 1: 最小服务与 Gin 路由

文件：

- `cmd/api/main.go`
- `internal/config/config.go`
- `internal/httpapi/server.go`
- `internal/httpapi/dto.go`
- `internal/httpapi/middleware.go`

目标：

- 使用 Gin 创建 router。
- 使用 `router.Group("/api/v1")` 管理 API。
- 使用 `ShouldBindJSON` 做请求绑定。
- 保持 handler 只做 transport 工作。

验证：

```powershell
go test ./internal/httpapi
go run ./cmd/api
```

## Task 2: 认证基础

文件：

- `internal/auth/password.go`
- `internal/auth/token.go`

目标：

- 使用 bcrypt 生成密码哈希。
- 校验明文密码与哈希。
- 使用 HMAC-SHA256 JWT 签发和解析用户身份。

验证：

```powershell
go test ./internal/auth
```

## Task 3: PostgreSQL 消息写入

文件：

- `internal/chat/service.go`
- `internal/chat/repository.go`
- `internal/postgres/outbox_store.go`

目标：

- 使用事务写入消息。
- 在同一个 conversation 内生成单调递增 sequence。
- 使用 `client_message_id` 做幂等。
- 同事务写入 `outbox_events`。

验证：

```powershell
docker compose up -d postgres
$env:TEST_DATABASE_URL="postgres://im:im@localhost:5432/im_course?sslmode=disable"
go test ./internal/chat
```

## Task 4: 增量同步

文件：

- `internal/sync/service.go`

目标：

- 按 `conversation_id` 和 `after_sequence` 拉取消息。
- 使用 `limit + 1` 判断是否还有下一页。
- 返回最新游标。

验证：

```powershell
go test ./internal/sync
```

## Task 5: 实时推送 Hub

文件：

- `internal/realtime/hub.go`

目标：

- 维护用户连接。
- 支持按 conversation 订阅。
- 广播时只投递给订阅者。
- 慢客户端不能阻塞整个 hub。

验证：

```powershell
go test ./internal/realtime
```

## Task 6: HTTP API

文件：

- `internal/httpapi/server.go`
- `api/openapi.yaml`

目标：

- 用 Gin 实现注册、登录、发消息、同步消息接口。
- Gin handler 只负责请求解析、调用 service、返回 JSON。

接口：

- `POST /api/v1/users`
- `POST /api/v1/sessions`
- `POST /api/v1/conversations`
- `POST /api/v1/conversations/:id/messages`
- `GET /api/v1/conversations/:id/messages?after=0`
- `GET /api/v1/ws`

## Task 7: React Web 对接

文件：

- `web/src/services/authApi.ts`
- `web/src/services/chatApi.ts`
- `web/src/hooks/useAuth.ts`
- `web/src/hooks/useMessages.ts`

目标：

- 实现登录、消息列表、发送消息。
- 使用浏览器 `WebSocket` 接收实时推送。

## Task 8: gRPC 微服务演进

文件：

- `proto/im/v1/*.proto`
- `internal/rpc/grpcclient`
- `internal/rpc/grpcserver`

目标：

- 让 gateway 继续对外提供 Gin HTTP/WebSocket。
- 内部服务之间使用 gRPC 通信。
- 应用层不要直接依赖 protobuf 生成类型。
