package realtime

import (
	"context"
	"testing"
	"time"

	"im-course-lab/internal/chat"
)

func TestHubBroadcastsOnlyToSubscribers(t *testing.T) {
	hub := NewHub()
	ctx := context.Background()

	sub, cleanupSub, err := hub.Register(ctx, 1, "sub")
	if err != nil {
		t.Fatalf("Register subscriber: %v", err)
	}
	defer cleanupSub()

	other, cleanupOther, err := hub.Register(ctx, 2, "other")
	if err != nil {
		t.Fatalf("Register other: %v", err)
	}
	defer cleanupOther()

	if err := hub.Subscribe(ctx, "sub", 10); err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	if err := hub.Broadcast(ctx, chat.Message{ConversationID: 10, Sequence: 1, Body: "hello"}); err != nil {
		t.Fatalf("Broadcast: %v", err)
	}

	select {
	case ev := <-sub:
		if ev.Type != "message.new" || ev.Message.Body != "hello" {
			t.Fatalf("unexpected event: %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatalf("subscriber did not receive event")
	}

	select {
	case ev := <-other:
		t.Fatalf("non-subscriber received event: %+v", ev)
	default:
	}
}
