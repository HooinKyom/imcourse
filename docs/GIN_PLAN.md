# Gin Plan

Gin is used only in the HTTP transport layer.

It belongs in:

- `cmd/api`
- `cmd/gateway`
- `internal/httpapi`

It must not leak into:

- `internal/auth`
- `internal/user`
- `internal/conversation`
- `internal/chat`
- `internal/sync`
- `internal/realtime`
- `internal/postgres`

## Why Gin

Gin improves the gateway and API layer:

- route groups such as `/api/v1`
- path params such as `:id`
- JSON binding through `ShouldBindJSON`
- middleware for request id, logging, recovery, auth, and CORS
- consistent JSON responses

Gin does not solve the core IM problems:

- message idempotency
- conversation-local sequence
- PostgreSQL transactions
- outbox delivery
- offline sync cursors
- WebSocket hub design
- gRPC service contracts

## Current Shape

Files:

- `internal/httpapi/server.go`
- `internal/httpapi/dto.go`
- `internal/httpapi/middleware.go`

The current server exposes:

- `GET /healthz`
- `POST /api/v1/users`
- `POST /api/v1/sessions`
- `POST /api/v1/conversations`
- `POST /api/v1/conversations/:id/messages`
- `GET /api/v1/conversations/:id/messages`
- `GET /api/v1/ws`

## Learning Order

1. Learn `gin.New`, `router.Use`, and `router.Group`.
2. Learn `ShouldBindJSON` and binding tags.
3. Learn `Param`, `Query`, and status codes.
4. Add auth middleware after JWT parsing works.
5. Add CORS only when the frontend needs it.
6. Keep handlers thin and call application services.

## Handler Rule

A Gin handler should do only transport work:

- parse path/query/body
- call a service
- map errors to HTTP status
- write JSON

It should not contain business rules such as membership validation, sequence allocation, or idempotency logic.

## Example

```go
func (s *Server) login(c *gin.Context) {
    var req loginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Call user/auth service here.
    c.JSON(http.StatusOK, gin.H{"token": token})
}
```

## Next Tasks

- Implement auth middleware.
- Add typed error mapping.
- Add CORS middleware for React dev server.
- Add request logging fields once observability work starts.
