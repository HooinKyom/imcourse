# Implementation Tasks

每个任务都模拟真实项目中的一个可交付切片，而不是孤立语法练习。更细的提示和简短示例代码见 `docs/IMPLEMENTATION_GUIDE.md`。

## T01 Auth and Session

Files:

- `internal/auth/password.go`
- `internal/auth/token.go`
- `internal/user/service.go`

Acceptance:

- Passwords are stored as bcrypt hashes.
- JWT contains `sub`, `iat`, and `exp`.
- Login rejects wrong password.

Command:

```powershell
.\scripts\test-task.ps1 auth
```

## T02 Conversation Membership

Files:

- `internal/conversation/service.go`
- `internal/postgres/conversation_store.go`

Acceptance:

- Creator is automatically a member.
- Direct conversation must contain exactly two members.
- Group conversation must contain at least two members.
- Duplicate members are rejected before touching the database.

## T03 Message Write Path

Files:

- `internal/chat/repository.go`
- `internal/chat/service.go`

Acceptance:

- Message sequence is monotonic per conversation.
- `client_message_id` makes send idempotent.
- Message body is JSON and supports multiple message kinds.
- Outbox event is written in the same transaction.

## T04 Offline Sync

Files:

- `internal/sync/service.go`

Acceptance:

- Pull uses `limit + 1`.
- Response trims to `limit`.
- Cursor advances to last returned sequence.
- Empty page keeps cursor unchanged.

Command:

```powershell
.\scripts\test-task.ps1 sync
```

## T05 Realtime Delivery

Files:

- `internal/realtime/hub.go`
- `internal/delivery/worker.go`

Acceptance:

- Client can register, subscribe, unsubscribe, and disconnect.
- Broadcast does not block forever on slow clients.
- Worker marks outbox events delivered only after dispatch succeeds.

Command:

```powershell
.\scripts\test-task.ps1 realtime
```

## T06 Web Integration

Files:

- `web/src/services/authApi.ts`
- `web/src/services/chatApi.ts`
- `web/src/hooks/useAuth.ts`
- `web/src/hooks/useMessages.ts`

Acceptance:

- Register/login from UI.
- Send text message with generated `clientMessageID`.
- Pull history on load.
- Receive realtime messages over WebSocket.

## T06.5 Gin HTTP Gateway

Files:

- `internal/httpapi/server.go`
- `internal/httpapi/dto.go`
- `internal/httpapi/middleware.go`

Acceptance:

- Routes are grouped under `/api/v1`.
- Request bodies use Gin binding structs.
- Path/query parameters are parsed in handlers.
- Business rules remain in services, not Gin handlers.
- `go test ./internal/httpapi` passes.

## T07 Microservice Runtime

Files:

- `cmd/gateway`
- `cmd/user-service`
- `cmd/conversation-service`
- `cmd/message-service`
- `cmd/sync-service`
- `proto/im/v1`
- `internal/rpc/grpcclient`
- `deploy/docker-compose.micro.yml`

Acceptance:

- Gateway is the only public Gin HTTP/WebSocket entry.
- User, conversation, message, and sync services can run as separate processes.
- Gateway calls internal services through gRPC, not direct package imports.
- Service URLs are loaded from config.
- WSL scripts can start and stop the microservice environment.

Start this task only after T01-T06 are clear. Microservices make debugging harder if the domain logic is still unfinished.

## T08 gRPC Contracts and Adapters

Files:

- `proto/im/v1/*.proto`
- `scripts/generate-proto.ps1`
- `internal/rpc/grpcclient`
- `internal/rpc/grpcserver`

Acceptance:

- User, conversation, message, and sync each have a v1 proto contract.
- Application-layer services do not depend on protobuf-generated types.
- Gateway can switch from local calls to gRPC client adapters.
- Error mapping uses gRPC status codes consistently.
