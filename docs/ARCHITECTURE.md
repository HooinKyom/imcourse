# Architecture

本项目不是复制某个开源仓库，而是借鉴成熟 IM 系统的工程边界：

- 网关层使用 Gin 处理 HTTP/WebSocket 协议、认证和连接生命周期。
- 应用层负责用例编排，例如注册、登录、建会话、发消息、同步消息。
- 领域层保存核心模型，例如用户、会话、消息、投递回执、设备。
- 基础设施层负责 PostgreSQL、配置、日志、指标和外部事件。
- 消息链路拆成写入、同步、在线投递和回执，方便以后替换为 Kafka/NATS。
- Gin 只属于 transport 层，领域服务和 PostgreSQL store 不依赖 Gin。
- 微服务阶段在 gateway 和内部服务之间使用 gRPC，而不是让浏览器直接接 gRPC。

## Runtime View

```mermaid
flowchart LR
  Web["React Web Client"] --> Gateway["cmd/gateway Gin HTTP + WebSocket"]
  Gateway -->|gRPC| User["user-service"]
  Gateway -->|gRPC| Conversation["conversation-service"]
  Gateway -->|gRPC| Message["message-service"]
  Gateway -->|gRPC| Sync["sync-service"]
  Message --> PG[("PostgreSQL")]
  Message --> Outbox["outbox_events"]
  Worker["cmd/worker delivery loop"] --> Outbox
  Worker --> Hub["realtime hub"]
  Hub --> Web
  Sync --> PG
```

## Message Lifecycle

1. Client sends `client_message_id`, `kind`, and JSON `body`.
2. Gateway authenticates the user.
3. Message service validates membership and idempotency key.
4. Message service writes `messages` in a transaction and assigns conversation-local `sequence`.
5. Message service writes an `outbox_events` row in the same transaction.
6. Worker dispatches outbox events to online subscribers.
7. Offline clients resume with `GET /messages?after=<last_sequence>`.

## Why PostgreSQL First

PostgreSQL is used as the source of truth. The course intentionally starts with transactional SQL before introducing queues, because sequence allocation, idempotency, and sync cursors are easier to reason about with one database.

## Why gRPC Later

gRPC is introduced after the modular monolith is stable. Earlier than that, it would blur the real learning target:

- business rules
- transaction boundaries
- idempotency
- message ordering
- sync cursors

Once those are stable, gRPC becomes the internal transport for multi-process services.

## Why Gin in the Gateway

Gin is introduced at the HTTP boundary to make routing, JSON binding, middleware, and error mapping explicit. It should not contain business rules. Handlers parse HTTP input, call services, and write HTTP responses.
