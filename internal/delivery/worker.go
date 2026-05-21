package delivery

import (
	"context"
	"errors"
	"time"

	"im-course-lab/internal/chat"
	"im-course-lab/internal/realtime"
)

var ErrNotImplemented = errors.New("TODO(course): implement delivery worker")

type OutboxEvent struct {
	ID        int64
	Type      string
	Message   chat.Message
	CreatedAt time.Time
}

type OutboxStore interface {
	FetchPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkDelivered(ctx context.Context, eventID int64) error
}

type Worker struct {
	store OutboxStore
	hub   *realtime.Hub
	limit int
}

func NewWorker(store OutboxStore, hub *realtime.Hub) *Worker {
	return &Worker{store: store, hub: hub, limit: 100}
}

func (w *Worker) RunOnce(ctx context.Context) error {
	_ = ctx
	_ = w.store
	_ = w.hub
	_ = w.limit
	// TODO(course): fetch pending outbox events, broadcast message.new, mark delivered.
	return ErrNotImplemented
}
