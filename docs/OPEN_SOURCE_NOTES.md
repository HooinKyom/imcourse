# Open Source Notes

参考过的公开项目/资料：

- OpenIM / Open-IM-Server: Go 服务端、WebSocket 通信、微服务/集群部署、可扩展消息模型。
- Tinode Chat: 多平台聊天产品形态、会话、订阅、消息模型。
- Gin: Go HTTP router、middleware、JSON binding 和 gateway 层组织方式。

本课程项目只借鉴架构思想，不复制实现代码。

## What We Borrow

- 从 IM 项目借鉴消息链路：写入、同步、实时投递、离线补偿。
- 从 Gin 借鉴 HTTP transport 层组织：路由分组、DTO 绑定、中间件。
- 从微服务实践借鉴 gateway 对外、gRPC 对内的边界。

## What We Keep as TODO

- 密码与 JWT
- Gin handler 到 service 的组装
- 消息 sequence 与幂等写入
- outbox 投递
- 离线同步游标
- WebSocket 订阅和广播
- gRPC adapter

这些 TODO 是 IM 后端最值得手写的部分。
