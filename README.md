# Go + Gin + PostgreSQL 微服务 IM 课程项目

这是一个面向已有 Node.js、MySQL、React 背景开发者的 Go 实战课程项目。目标是逐步完成一个接近真实工程的实时聊天系统：Gin HTTP 网关、认证、会话、消息写入、离线同步、WebSocket 推送、outbox 投递，以及后续的微服务和 gRPC 演进。

项目保留关键 `TODO(course)`，你需要按文档逐步补齐实现，并运行对应测试验证。

## 快速开始

```powershell
cd D:\golang\im-course-lab
go mod tidy
go test ./...
```

首次运行测试会失败，这是预期行为。失败点就是当前任务需要实现的代码。

## 项目结构

```text
cmd/api/              单体 API 入口，适合早期学习
cmd/gateway/          Gin HTTP + WebSocket 网关入口
cmd/worker/           outbox 投递 worker 入口
api/openapi.yaml      HTTP API 契约
proto/                gRPC proto 契约
config/               配置示例
internal/httpapi/     Gin router、DTO、middleware
internal/auth/        密码哈希与 JWT
internal/user/        用户注册与登录
internal/conversation 会话与成员关系
internal/chat/        消息写入与查询
internal/sync/        离线消息同步
internal/realtime/    WebSocket Hub
internal/delivery/    outbox worker
internal/postgres/    PostgreSQL store 骨架
internal/rpc/         微服务阶段的 RPC 边界
migrations/           PostgreSQL schema
web/                  Vite + React 聊天工作台
docs/                 架构、任务和课程说明
```

## 关键文档

- `docs/FROM_SCRATCH_PLAN.md`: 从零开始逐日编写顺序
- `docs/IMPLEMENTATION_GUIDE.md`: 每个任务的简短示例代码和提示
- `docs/ARCHITECTURE.md`: 项目分层和消息链路
- `docs/GIN_PLAN.md`: Gin 在 HTTP 网关层的作用和学习顺序
- `docs/GRPC_PLAN.md`: 何时引入 gRPC，以及 proto 和服务拆分顺序

## 推荐学习顺序

1. `cmd/api`、`internal/config`: 启动最小服务。
2. `internal/httpapi`: 使用 Gin 建路由、DTO、middleware。
3. `internal/auth`、`internal/user`: 实现密码哈希、JWT、注册登录。
4. `internal/conversation`: 实现会话和成员关系。
5. `internal/chat`: 实现消息写入、幂等和 sequence。
6. `internal/sync`: 实现离线消息同步。
7. `web/src/services`: 补齐 React 前端与后端交互。
8. `internal/realtime`、`internal/delivery`: 实现实时推送和 outbox。
9. `proto/im/v1`、`internal/rpc`: 在微服务阶段引入 gRPC。

## 常用命令

```powershell
go test ./internal/httpapi
go test ./internal/auth
go test ./internal/chat
go test ./internal/sync
go test ./internal/realtime
go test ./internal/conversation
go run ./cmd/api
.\scripts\generate-proto.ps1
```

前端：

```powershell
cd web
npm install
npm run dev
```

## 数据库

本项目使用 PostgreSQL。你可以通过 Docker 启动：

```powershell
docker compose up -d postgres
```

默认连接串：

```text
postgres://im:im@localhost:5432/im_course?sslmode=disable
```

## Gin 的定位

Gin 只属于 HTTP transport 层。它负责路由、JSON 绑定、中间件和 HTTP 响应；不要把 Gin 类型传进 `chat`、`conversation`、`sync`、`postgres` 等业务和存储模块。

## 开源借鉴说明

参考方向记录在 `docs/OPEN_SOURCE_NOTES.md`。本项目只借鉴工程边界和消息链路设计，不复制第三方实现代码。
