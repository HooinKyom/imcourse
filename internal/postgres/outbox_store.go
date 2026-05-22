package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"im-course-lab/internal/delivery"

	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxStore struct {
	db *pgxpool.Pool
}

func NewOutboxStore(db ...*pgxpool.Pool) *OutboxStore {
	store := &OutboxStore{}
	if len(db) > 0 {
		store.db = db[0]
	}
	return store
}

func (s *OutboxStore) FetchPending(ctx context.Context, limit int) ([]delivery.OutboxEvent, error) {
	if s.db == nil {
		return nil, errors.New("postgres outbox store requires a database pool")
	}
	if limit <= 0 {
		limit = 100
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id, event_type, payload, created_at
		FROM outbox_events
		WHERE delivered_at IS NULL
		  AND available_at <= now()
		ORDER BY available_at ASC, id ASC
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]delivery.OutboxEvent, 0)
	for rows.Next() {
		var event delivery.OutboxEvent
		var payload []byte
		if err := rows.Scan(&event.ID, &event.Type, &payload, &event.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(payload, &event.Message); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return events, nil
}

func (s *OutboxStore) MarkDelivered(ctx context.Context, eventID int64) error {
	if s.db == nil {
		return errors.New("postgres outbox store requires a database pool")
	}

	_, err := s.db.Exec(ctx, `
		UPDATE outbox_events
		SET delivered_at = now()
		WHERE id = $1
	`, eventID)
	return err
}
