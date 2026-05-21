package sync

import (
	"context"
	"testing"

	"im-course-lab/internal/chat"
)

type fakeRepo struct {
	messages []chat.Message
}

func (f fakeRepo) SendMessage(context.Context, chat.SendMessageInput) (chat.Message, error) {
	panic("not used")
}

func (f fakeRepo) ListMessagesAfter(ctx context.Context, conversationID, afterSequence int64, limit int) ([]chat.Message, error) {
	_ = ctx
	var out []chat.Message
	for _, msg := range f.messages {
		if msg.ConversationID == conversationID && msg.Sequence > afterSequence {
			out = append(out, msg)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func TestPullComputesCursorAndHasMore(t *testing.T) {
	svc := NewService(fakeRepo{messages: []chat.Message{
		{ConversationID: 1, Sequence: 1, Body: "a"},
		{ConversationID: 1, Sequence: 2, Body: "b"},
		{ConversationID: 1, Sequence: 3, Body: "c"},
	}})

	got, err := svc.Pull(context.Background(), 1, 0, 2)
	if err != nil {
		t.Fatalf("Pull returned error: %v", err)
	}
	if len(got.Messages) != 2 {
		t.Fatalf("len(Messages) = %d, want 2", len(got.Messages))
	}
	if got.NextSequence != 2 {
		t.Fatalf("NextSequence = %d, want 2", got.NextSequence)
	}
	if !got.HasMore {
		t.Fatalf("HasMore = false, want true")
	}
}
