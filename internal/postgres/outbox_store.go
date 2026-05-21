package postgres

import (
	"context"

	"im-course-lab/internal/delivery"
)

type OutboxStore struct{}

func NewOutboxStore() *OutboxStore {
	return &OutboxStore{}
}

func (s *OutboxStore) FetchPending(ctx context.Context, limit int) ([]delivery.OutboxEvent, error) {
	_ = ctx
	_ = limit
	// TODO(course): SELECT pending rows FOR UPDATE SKIP LOCKED in a transaction.
	return nil, ErrNotImplemented
}

func (s *OutboxStore) MarkDelivered(ctx context.Context, eventID int64) error {
	_ = ctx
	_ = eventID
	// TODO(course): UPDATE outbox_events SET delivered_at = now().
	return ErrNotImplemented
}
