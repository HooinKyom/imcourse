# Implementation Guide with Hints

这份文档把课程任务拆得更细。每个任务都有简要示例代码，示例只说明写法方向，不是完整答案。

## T01 Password Hashing

Files:

- `internal/auth/password.go`

Goal:

- 使用 bcrypt 保存密码。
- 不要明文保存密码。

Hint:

```go
hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
if err != nil {
    return "", err
}
return string(hash), nil
```

Test:

```powershell
go test ./internal/auth -run TestHashAndCheckPassword
```

## T02 JWT Session

Files:

- `internal/auth/token.go`

Goal:

- 签发 HS256 JWT。
- claim 至少包含 `sub` 和 `exp`。
- 解析时校验签名算法和过期时间。

Hint:

```go
claims := jwt.MapClaims{
    "sub": strconv.FormatInt(userID, 10),
    "exp": s.now().Add(ttl).Unix(),
}
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
return token.SignedString(s.secret)
```

Test:

```powershell
go test ./internal/auth -run TestTokenIssueAndParse
```

## T03 User Registration

Files:

- `internal/user/service.go`
- `internal/postgres/user_store.go`

Goal:

- 注册时校验用户名和密码。
- 调用 `auth.HashPassword`。
- 将用户保存到 PostgreSQL。

Hint:

```go
row := pool.QueryRow(ctx, `
    INSERT INTO users (username, display_name, password_hash)
    VALUES ($1, $2, $3)
    RETURNING id, username, display_name, password_hash, created_at
`, u.Username, u.DisplayName, u.PasswordHash)
```

Practice:

- 给 `internal/user` 增加 store fake 测试。
- 给 PostgreSQL store 增加集成测试。

## T04 Conversation Creation

Files:

- `internal/conversation/service.go`
- `internal/postgres/conversation_store.go`

Goal:

- 支持 direct 和 group。
- 创建者必须自动加入会话。
- 成员去重。
- 数据库写入必须使用事务。

Hint:

```go
tx, err := pool.Begin(ctx)
if err != nil {
    return Conversation{}, err
}
defer tx.Rollback(ctx)

// insert conversation
// insert conversation_members

if err := tx.Commit(ctx); err != nil {
    return Conversation{}, err
}
```

Test:

```powershell
go test ./internal/conversation
```

## T05 Message Validation

Files:

- `internal/chat/service.go`

Goal:

- `client_message_id` 必填。
- text 消息 body 不能为空。
- 非法 kind 要拒绝。
- 发送者必须是会话成员。

Hint:

```go
if strings.TrimSpace(in.ClientMessageID) == "" {
    return Message{}, ErrMissingClientKey
}
if !in.Kind.Valid() {
    return Message{}, ErrInvalidKind
}
```

Test:

```powershell
go test ./internal/chat -run TestService
```

## T06 Message Write Transaction

Files:

- `internal/chat/repository.go`

Goal:

- 在一个事务内完成：
  - 校验 conversation 存在并锁定。
  - 查询当前最大 sequence。
  - 插入消息。
  - 插入 outbox event。

Hint:

```go
tx, err := r.db.Begin(ctx)
if err != nil {
    return Message{}, err
}
defer tx.Rollback(ctx)

var nextSeq int64
err = tx.QueryRow(ctx, `
    SELECT COALESCE(MAX(sequence), 0) + 1
    FROM messages
    WHERE conversation_id = $1
`, in.ConversationID).Scan(&nextSeq)
```

Important:

- 实际并发场景下，先锁 conversation 行再分配 sequence。
- 用 `client_message_id` 做唯一索引，避免客户端重试导致重复消息。

Integration Test:

```powershell
docker compose up -d postgres
$env:TEST_DATABASE_URL="postgres://im:im@localhost:5432/im_course?sslmode=disable"
go test ./internal/chat
```

## T07 Offline Sync

Files:

- `internal/sync/service.go`

Goal:

- 使用 `limit + 1` 判断是否还有下一页。
- 返回消息数量最多为 `limit`。
- `NextSequence` 等于最后一条返回消息的 sequence。
- 空结果时游标保持不变。

Hint:

```go
rows, err := s.repo.ListMessagesAfter(ctx, conversationID, afterSequence, limit+1)
if err != nil {
    return Result{}, err
}
hasMore := len(rows) > limit
if hasMore {
    rows = rows[:limit]
}
```

Test:

```powershell
go test ./internal/sync
```

## T08 Realtime Hub

Files:

- `internal/realtime/hub.go`

Goal:

- 注册 client。
- client 订阅 conversation。
- 广播消息给订阅者。
- 慢连接不能阻塞整个 Hub。

Hint:

```go
select {
case client.events <- event:
default:
    // Drop or record slow-client metric.
}
```

Test:

```powershell
go test ./internal/realtime
```

## T09 Outbox Worker

Files:

- `internal/delivery/worker.go`
- `internal/postgres/outbox_store.go`

Goal:

- 拉取 pending outbox events。
- 调用 realtime hub 广播。
- 成功后标记 delivered。

Hint:

```go
events, err := w.store.FetchPending(ctx, w.limit)
if err != nil {
    return err
}
for _, event := range events {
    if err := w.hub.Broadcast(ctx, event.Message); err != nil {
        return err
    }
    if err := w.store.MarkDelivered(ctx, event.ID); err != nil {
        return err
    }
}
```

## T10 Web API Integration

Files:

- `web/src/services/authApi.ts`
- `web/src/services/chatApi.ts`
- `web/src/hooks/useAuth.ts`
- `web/src/hooks/useMessages.ts`

Goal:

- 注册、登录、拉消息、发消息、连接 WebSocket。
- 练习 React 的组件拆分、hooks、service 层和类型定义。

Hint:

```ts
const res = await fetch(`${API_BASE}/api/v1/sessions`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username, password })
});
```

React structure:

```text
web/src/
  components/       presentational components
  hooks/            stateful React hooks
  pages/            route-level screens
  services/         backend API calls
  types/            shared TypeScript types
```

Suggested React practice:

- Move form validation into `AuthPanel`.
- Add optimistic UI in `useMessages`.
- Add `useWebSocket` hook.
- Add localStorage persistence for session token.
- Add React Router when more pages are needed.

## T10.5 Gin HTTP Gateway

Files:

- `internal/httpapi/server.go`
- `internal/httpapi/dto.go`
- `internal/httpapi/middleware.go`

Goal:

- 用 Gin 组织 HTTP API。
- 学会 route group、JSON binding、path param、query param 和 middleware。
- 保持 Gin 只在 HTTP transport 层。

Hint:

```go
router := gin.New()
router.Use(gin.Logger(), gin.Recovery())

api := router.Group("/api/v1")
api.POST("/sessions", s.login)
api.POST("/conversations/:id/messages", s.sendMessage)
```

Hint:

```go
var req loginRequest
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
}
```

Test:

```powershell
go test ./internal/httpapi
```

Design rule:

- Gin handler 只解析 HTTP 输入、调用 service、返回 HTTP 响应。
- 不要在 Gin handler 里写 sequence 分配、成员校验、幂等写入等业务规则。

## T11 Microservice Split

Files to add later:

- `cmd/user-service`
- `cmd/conversation-service`
- `cmd/message-service`
- `cmd/sync-service`
- `proto/im/v1/*.proto`
- `internal/rpc/grpcclient`
- `internal/rpc/grpcserver`
- `deploy/docker-compose.micro.yml`

Goal:

- 从模块化单体演进为多进程服务。
- 服务间优先定义接口，再落地为 gRPC。
- WSL 负责运行 Docker Compose 和多服务脚本。

Hint:

```go
type MessageClient interface {
    Send(ctx context.Context, in SendMessageInput) (Message, error)
}
```

先定义接口，再决定本地调用、HTTP 调用还是 gRPC 调用。

## T12 gRPC Contracts

Files:

- `proto/im/v1/user.proto`
- `proto/im/v1/conversation.proto`
- `proto/im/v1/message.proto`
- `proto/im/v1/sync.proto`
- `scripts/generate-proto.ps1`

Goal:

- 定义 user, conversation, message, sync 的内部 RPC 契约。
- 保持 proto message 和领域模型解耦。

Hint:

```proto
syntax = "proto3";

package im.v1;

option go_package = "im-course-lab/gen/im/v1;imv1";
```

Command:

```powershell
.\scripts\generate-proto.ps1
```

Design rule:

- 浏览器 DTO 不要直接复用 protobuf 生成类型。
- `internal/chat`、`internal/user` 等应用层继续使用自己的输入输出结构。

## T13 gRPC Adapters

Files:

- `internal/rpc/grpcclient`
- `internal/rpc/grpcserver`
- `cmd/gateway`

Goal:

- 把 gateway 到内部服务的调用切换成 gRPC。
- 统一处理 timeout、metadata 和错误码映射。

Hint:

```go
ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
defer cancel()
```

Error mapping:

- 参数错误 -> `codes.InvalidArgument`
- 未认证 -> `codes.Unauthenticated`
- 权限不足 -> `codes.PermissionDenied`
- 资源不存在 -> `codes.NotFound`
