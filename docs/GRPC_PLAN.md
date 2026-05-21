# gRPC Plan

这份文档定义项目何时引入 gRPC，以及引入后的边界。

## Why gRPC here

本项目当前保留 Gin HTTP 和 WebSocket 作为第一阶段主线，因为它更适合学习：

- JWT 和用户认证
- PostgreSQL 事务
- 会话与成员关系
- 消息幂等与 sequence
- 离线同步
- 实时投递

gRPC 适合在这些业务规则已经稳定之后加入，用来解决多进程服务之间的内部通信。

## Where gRPC fits

外部边界：

- 浏览器到网关：Gin HTTP + WebSocket

内部边界：

- gateway -> user-service: gRPC
- gateway -> conversation-service: gRPC
- gateway -> message-service: gRPC
- gateway -> sync-service: gRPC

这意味着：

- 用户不会直接访问 gRPC 服务
- gRPC 是服务间协议，不是浏览器协议
- Gin 是外部 HTTP 网关框架，不用于内部服务间 RPC

## Service Split Order

建议顺序：

1. `gateway`
2. `user-service`
3. `message-service`
4. `sync-service`
5. `conversation-service`

## Proto Layout

```text
proto/
  im/v1/
    user.proto
    conversation.proto
    message.proto
    sync.proto
```

原则：

- 一个业务域一个 proto 文件
- `v1` 保留版本号
- 浏览器 DTO 和 proto message 不强绑定

## Learning Sequence

1. 先定义 `internal/rpc/grpcclient` 里的 Go 接口
2. 再写 `.proto`
3. 再用 `protoc` 生成代码
4. 再写 gRPC server adapter
5. 最后在 `gateway` 里替换本地调用为 gRPC client

## Error Mapping

- 参数错误 -> `codes.InvalidArgument`
- 未认证 -> `codes.Unauthenticated`
- 权限不足 -> `codes.PermissionDenied`
- 资源不存在 -> `codes.NotFound`
- 冲突/幂等冲突 -> `codes.AlreadyExists`
- 数据库不可用 -> `codes.Unavailable`
