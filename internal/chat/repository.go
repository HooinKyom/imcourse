package chat

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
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
	if in.Kind == "" {
		in.Kind = MessageKindText
	}
	if len(in.BodyJSON) == 0 {
		in.BodyJSON = json.RawMessage(`{}`)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Message{}, err
	}
	defer tx.Rollback(ctx)

	if in.ClientMessageID != "" {
		msg, err := scanMessage(tx.QueryRow(ctx, `
			SELECT
				id,
				conversation_id,
				sender_id,
				client_message_id,
				sequence,
				kind,
				body,
				body_json,
				created_at
			FROM messages
			WHERE conversation_id = $1
			  AND sender_id = $2
			  AND client_message_id = $3
			  AND client_message_id <> ''
		`, in.ConversationID, in.SenderID, in.ClientMessageID))
		if err == nil {
			if err := tx.Commit(ctx); err != nil {
				return Message{}, err
			}
			return msg, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Message{}, err
		}
	}

	var conversationID int64
	if err := tx.QueryRow(ctx, `
		SELECT id
		FROM conversations
		WHERE id = $1
		FOR UPDATE
	`, in.ConversationID).Scan(&conversationID); err != nil {
		return Message{}, err
	}

	var maxSequence int64
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(sequence), 0)
		FROM messages
		WHERE conversation_id = $1
	`, in.ConversationID).Scan(&maxSequence); err != nil {
		return Message{}, err
	}

	msg, err := scanMessage(tx.QueryRow(ctx, `
		INSERT INTO messages (
			conversation_id,
			sender_id,
			client_message_id,
			sequence,
			kind,
			body,
			body_json
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING
			id,
			conversation_id,
			sender_id,
			client_message_id,
			sequence,
			kind,
			body,
			body_json,
			created_at
	`, in.ConversationID, in.SenderID, in.ClientMessageID, maxSequence+1, in.Kind, in.Body, in.BodyJSON))
	if err != nil {
		return Message{}, err
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return Message{}, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO outbox_events (
			aggregate_type,
			aggregate_id,
			event_type,
			payload
		)
		VALUES ($1, $2, $3, $4)
	`, "message", msg.ID, "message.created", payload); err != nil {
		return Message{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return Message{}, err
	}

	return msg, nil
}

func (r *SQLRepository) ListMessagesAfter(ctx context.Context, conversationID, afterSequence int64, limit int) ([]Message, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			conversation_id,
			sender_id,
			client_message_id,
			sequence,
			kind,
			body,
			body_json,
			created_at
		FROM messages
		WHERE conversation_id = $1
		  AND sequence > $2
		ORDER BY sequence ASC
		LIMIT $3
	`, conversationID, afterSequence, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		msg, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return messages, nil
}

type messageScanner interface {
	Scan(dest ...any) error
}

func scanMessage(row messageScanner) (Message, error) {
	var msg Message
	if err := row.Scan(
		&msg.ID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.ClientMessageID,
		&msg.Sequence,
		&msg.Kind,
		&msg.Body,
		&msg.BodyJSON,
		&msg.CreatedAt,
	); err != nil {
		return Message{}, err
	}
	return msg, nil
}
