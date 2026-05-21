package chat

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotImplemented = errors.New("TODO(course): implement this function")

type Repository interface {
	SendMessage(ctx context.Context, in SendMessageInput) (Message, error)
	ListMessagesAfter(ctx context.Context, conversationID, afterSequence int64, limit int) ([]Message, error)
}

type SQLRepository struct {
	db *pgxpool.Pool
}

func NewSQLRepository(db *pgxpool.Pool) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) SendMessage(ctx context.Context, in SendMessageInput) (Message, error) {
	_ = ctx
	_ = in
	_ = r.db
	// TODO(course): use a transaction, compute next sequence per conversation, insert and return the message.
	// Hint: SELECT COALESCE(MAX(sequence), 0) + 1 ... FOR UPDATE is not valid with aggregate.
	// Prefer locking the conversation row first, then reading max(sequence), then inserting.
	return Message{}, ErrNotImplemented
}

func (r *SQLRepository) ListMessagesAfter(ctx context.Context, conversationID, afterSequence int64, limit int) ([]Message, error) {
	_ = ctx
	_ = conversationID
	_ = afterSequence
	_ = limit
	_ = r.db
	// TODO(course): query messages ordered by sequence ascending.
	return nil, ErrNotImplemented
}
