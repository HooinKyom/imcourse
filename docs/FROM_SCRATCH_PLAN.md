# From Scratch Plan

这份文档面向“从零开始手写整个项目”的过程，不依赖当前仓库已有代码。目标不是一次性把所有目录都建完，而是按可运行链路逐步推进。

原则：

- 每一步都要能编译、能运行，或者能跑测试。
- 先单体，后实时，最后微服务。
- 先业务主链路，后扩展能力。
- 先最小闭环，后抽象重构。

## Day 1: 启动最小 HTTP 服务

目标：

- 仓库能启动一个 Go HTTP 服务。
- `GET /healthz` 返回 `200`.
- 使用 Gin 而不是直接手写 `http.ServeMux`。

先创建目录：

```text
im-course-lab/
  go.mod
  README.md
  cmd/api/
  internal/config/
  internal/httpapi/
```

先写这些文件：

1. `go.mod`
2. `cmd/api/main.go`
3. `internal/config/config.go`
4. `internal/httpapi/server.go`
5. `internal/httpapi/middleware.go`
6. `internal/httpapi/dto.go`

建议先写的最小内容：

- `config.Load()` 返回 `Addr`
- `Server.Routes()` 返回 Gin router
- `/healthz` 返回 `{"status":"ok"}`

当天完成后必须验证：

```powershell
go run ./cmd/api
```

然后访问：

```text
http://localhost:8080/healthz
```

退出标准：

- 项目能启动
- 路由能返回 JSON
- `go test ./internal/httpapi` 能通过

## Day 1.5: Gin 请求绑定与中间件

目标：

- 学会 Gin 的 route group、DTO binding、middleware。
- 为后续注册、登录、消息接口做 transport 层准备。

要写的内容：

1. `router.Group("/api/v1")`
2. `loginRequest`
3. `registerRequest`
4. `createConversationRequest`
5. `sendMessageRequest`
6. `requestID()` middleware

当天命令：

```powershell
go test ./internal/httpapi
```

退出标准：

- `/healthz` 测试通过
- 登录接口缺少字段时返回 `400`
- handler 里没有业务规则，只保留 TODO 和请求解析

## Day 2: 认证基础

目标：

- 写完密码哈希和 JWT。
- 建立“先测试，再补实现”的节奏。

创建目录：

```text
internal/auth/
```

先写这些文件：

1. `internal/auth/password.go`
2. `internal/auth/password_test.go`
3. `internal/auth/token.go`
4. `internal/auth/token_test.go`

实现顺序：

1. `HashPassword`
2. `CheckPassword`
3. `TokenService.Issue`
4. `TokenService.Parse`

建议依赖：

- `golang.org/x/crypto/bcrypt`
- `github.com/golang-jwt/jwt/v5`

当天命令：

```powershell
go mod tidy
go test ./internal/auth
```

退出标准：

- 认证模块测试通过

## Day 3: 跑通 PostgreSQL

目标：

- 本地有数据库
- 服务知道怎么连数据库
- 最小 schema 能初始化

创建目录：

```text
docker-compose.yml
migrations/
internal/db/
```

先写这些文件：

1. `docker-compose.yml`
2. `migrations/001_init.sql`
3. `internal/db/postgres.go`

第一版数据库表只保留：

- `users`
- `conversations`
- `conversation_members`
- `messages`

当天命令：

```powershell
docker compose up -d postgres
```

验证连接：

```powershell
go run ./cmd/api
```

这一阶段可以还不在 `main.go` 真正使用数据库，但你至少要确认数据库容器正常启动，建表脚本可执行。

退出标准：

- PostgreSQL 正常运行
- 初始 schema 可落地

## Day 4: 用户注册与登录

目标：

- 有用户模型
- 有用户服务
- 有 PostgreSQL user store

创建目录：

```text
internal/user/
internal/postgres/
```

先写这些文件：

1. `internal/user/model.go`
2. `internal/user/service.go`
3. `internal/postgres/user_store.go`

先实现这些能力：

- `Register`
- `FindByUsername`
- `Authenticate`

实现顺序：

1. 先定义 `user.Store` 接口
2. 先写 `user.Service`
3. 再写 `postgres.UserStore`

为什么这样排：

- 先写 service，能先把业务规则想清楚
- store 放后面，避免一开始被 SQL 细节打断

当天建议补接口：

- `POST /api/v1/users`
- `POST /api/v1/sessions`

这两个接口在 `internal/httpapi` 中使用 Gin `ShouldBindJSON` 解析请求，然后调用 `user.Service` 和 `auth.TokenService`。

当天命令：

```powershell
go test ./internal/auth
go run ./cmd/api
```

退出标准：

- 能注册用户
- 能校验密码
- 能签发 token

## Day 5: 会话模型

目标：

- 实现 direct/group conversation
- 实现成员关系

创建目录：

```text
internal/conversation/
```

先写这些文件：

1. `internal/conversation/model.go`
2. `internal/conversation/service.go`
3. `internal/conversation/service_test.go`
4. `internal/postgres/conversation_store.go`

先写业务规则：

- direct 必须两人
- group 至少两人
- 创建者自动入会
- member 去重

当天命令：

```powershell
go test ./internal/conversation
```

然后补接口：

- `POST /api/v1/conversations`

退出标准：

- 可以创建会话
- 可以判断用户是否是成员

## Day 6: 消息写入主链路

目标：

- 写消息模型
- 完成消息参数校验
- 完成消息事务写入

创建目录：

```text
internal/chat/
```

先写这些文件：

1. `internal/chat/model.go`
2. `internal/chat/service.go`
3. `internal/chat/service_test.go`
4. `internal/chat/repository.go`
5. `internal/chat/repository_test.go`

先做 service 层：

- `client_message_id` 必填
- `kind` 合法
- text body 非空
- sender 必须是 conversation member

再做 repository 层：

- 开事务
- 锁定会话
- 查询并分配下一个 `sequence`
- 插入消息

第一版不要急着做：

- outbox
- receipt
- edit/delete

当天命令：

```powershell
go test ./internal/chat
```

如果已经接上数据库：

```powershell
$env:TEST_DATABASE_URL="postgres://im:im@localhost:5432/im_course?sslmode=disable"
go test ./internal/chat
```

退出标准：

- 能写入消息
- 同一 conversation 内 sequence 单调递增

## Day 7: 离线同步

目标：

- 客户端断线重连后可以拉增量消息

创建目录：

```text
internal/sync/
```

先写这些文件：

1. `internal/sync/service.go`
2. `internal/sync/service_test.go`

只做一件事：

- 按 `after_sequence` 拉消息

关键点：

- 用 `limit + 1` 判断是否还有下一页
- `NextSequence` 取最后一条已返回消息的 sequence
- 空页时游标不变

当天命令：

```powershell
go test ./internal/sync
```

然后补接口：

- `GET /api/v1/conversations/{id}/messages?after=0`

退出标准：

- 历史消息可以分页同步

## Day 8: 前后端第一个闭环

目标：

- Web 页面能登录
- 能拉消息
- 能发消息

先创建前端：

```text
web/
  package.json
  index.html
  tsconfig.json
  vite.config.ts
  src/
    main.tsx
    App.tsx
    services/
    hooks/
    components/
    types/
```

推荐顺序：

1. `src/main.tsx`
2. `src/App.tsx`
3. `src/types/chat.ts`
4. `src/types/auth.ts`
5. `src/services/http.ts`
6. `src/services/authApi.ts`
7. `src/services/chatApi.ts`
8. `src/hooks/useAuth.ts`
9. `src/hooks/useMessages.ts`
10. `src/components/*`

这一阶段只接四个动作：

- 注册
- 登录
- 拉取消息
- 发送消息

WebSocket 先不做。

当天命令：

```powershell
cd web
npm install
npm run dev
```

退出标准：

- 用户能从网页操作最小聊天链路

## Day 9: 实时消息

目标：

- 服务端支持 WebSocket
- 在线用户收到实时消息

创建目录：

```text
internal/realtime/
```

先写这些文件：

1. `internal/realtime/hub.go`
2. `internal/realtime/hub_test.go`
3. `internal/httpapi/server.go` 里的 websocket handler

先做 hub 的最小能力：

- `Register`
- `Subscribe`
- `Broadcast`
- `cleanup`

关键要求：

- 广播不能被慢客户端永久阻塞
- 订阅是按 conversation 做，不是全量广播

当天命令：

```powershell
go test ./internal/realtime
```

前端这时补：

- `connectMessages(...)`
- WebSocket 订阅逻辑

退出标准：

- 第二个浏览器窗口能实时收到消息

## Day 10: outbox 与后台 worker

目标：

- 把“消息写入”和“在线投递”拆开
- 学习真实系统的一致性模式

创建目录：

```text
internal/delivery/
internal/eventbus/
cmd/worker/
```

新增文件：

1. `migrations/002_outbox.sql`
2. `internal/delivery/worker.go`
3. `internal/postgres/outbox_store.go`
4. `cmd/worker/main.go`

实现顺序：

1. 给 `messages` 写入流程增加 `outbox_events`
2. 写 worker `RunOnce`
3. 成功广播后标记 `delivered_at`

为什么这一步放最后：

- 它依赖消息写入已经稳定
- 它是“真实工程增强”，不是最小聊天闭环必须项

退出标准：

- 消息落库和消息投递解耦

## Day 11+: 微服务拆分

目标：

- 从模块化单体演进到多进程服务
- 运行环境切到 WSL 更合适

建议新增：

```text
cmd/gateway/
cmd/user-service/
cmd/conversation-service/
cmd/message-service/
cmd/sync-service/
proto/im/v1/
internal/rpc/grpcclient/
internal/rpc/grpcserver/
deploy/
  docker-compose.micro.yml
scripts/wsl/
```

拆分顺序：

1. 先拆 `gateway`
2. 再拆 `user-service`
3. 再拆 `message-service`
4. 再拆 `sync-service`
5. 最后拆 `conversation-service`

原因：

- 网关是边界最清楚的服务
- 用户和消息是最核心的两个能力
- sync 是 message 的读侧，适合后拆

微服务阶段建议全部在 WSL 跑：

- Docker Compose
- PostgreSQL
- Redis
- NATS/Kafka
- 多个 Go 服务
- protoc 和 gRPC 代码生成

### gRPC 加入顺序

不要一开始就在 Day 1-10 引入 gRPC。正确顺序是：

1. 单体业务逻辑稳定
2. 为内部服务定义 Go 接口
3. 新增 `proto/im/v1/*.proto`
4. 使用 `scripts/generate-proto.ps1`
5. 编写 gRPC server/client adapter
6. 最后在 `gateway` 中替换本地调用

浏览器侧仍然保持 HTTP + WebSocket。gRPC 只用于内部服务间通信。

退出标准：

- 网关成为唯一入口
- 服务间通过 HTTP 或 gRPC 通信

## 每天都要做的事

每天结束前都做下面四件事：

1. 跑测试
2. 手动验证一个接口
3. 更新 `README.md`
4. 记录下一个最小可交付目标

## 常见错误顺序

不要这样写：

1. 一开始就把所有目录都创建完
2. 先写前端页面再补后端
3. 先上微服务再验证单体链路
4. 一开始就引入 Redis、Kafka、gRPC、Prometheus
5. 没有测试就直接堆逻辑

这些做法会让你在第 3 天之前失去调试能力。

## 建议里程碑

你应该按这四个里程碑推进：

1. `healthz` 跑通
2. 注册/登录跑通
3. 会话/发消息/拉消息跑通
4. WebSocket/outbox/微服务演进

如果第 3 个里程碑还没稳定，就不要进入第 4 个。
