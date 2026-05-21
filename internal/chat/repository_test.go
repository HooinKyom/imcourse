package chat

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSQLRepositoryMessageSequencing(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL repository tests")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		TRUNCATE messages, conversation_members, conversations, users RESTART IDENTITY CASCADE;
		INSERT INTO users (id, username, password_hash) VALUES (42, 'alice', 'hash');
		INSERT INTO conversations (id, title) VALUES (100, 'general');
		INSERT INTO conversation_members (conversation_id, user_id) VALUES (100, 42);
	`)
	if err != nil {
		t.Fatalf("seed database: %v", err)
	}

	repo := NewSQLRepository(pool)

	msg, err := repo.SendMessage(ctx, SendMessageInput{
		ConversationID: 100,
		SenderID:       42,
		Body:           "hello",
	})
	if err != nil {
		t.Fatalf("SendMessage returned error: %v", err)
	}
	if msg.ConversationID != 100 || msg.SenderID != 42 || msg.Body != "hello" {
		t.Fatalf("message fields were not preserved: %+v", msg)
	}
	if msg.Sequence <= 0 {
		t.Fatalf("sequence must be assigned")
	}

	second, err := repo.SendMessage(ctx, SendMessageInput{
		ConversationID: 100,
		SenderID:       42,
		Body:           "again",
	})
	if err != nil {
		t.Fatalf("second SendMessage returned error: %v", err)
	}
	if second.Sequence != msg.Sequence+1 {
		t.Fatalf("second sequence = %d, want %d", second.Sequence, msg.Sequence+1)
	}
}
