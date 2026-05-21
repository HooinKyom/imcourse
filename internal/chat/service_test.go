package chat

import (
	"context"
	"testing"
)

type captureRepo struct {
	in SendMessageInput
}

func (r *captureRepo) SendMessage(ctx context.Context, in SendMessageInput) (Message, error) {
	_ = ctx
	r.in = in
	return Message{ConversationID: in.ConversationID, SenderID: in.SenderID, Body: in.Body, Kind: in.Kind}, nil
}

func (r *captureRepo) ListMessagesAfter(context.Context, int64, int64, int) ([]Message, error) {
	panic("not used")
}

func TestServiceRejectsMissingClientMessageID(t *testing.T) {
	svc := NewService(&captureRepo{}, nil)
	_, err := svc.Send(context.Background(), SendMessageInput{
		ConversationID: 1,
		SenderID:       2,
		Body:           "hello",
	})
	if err != ErrMissingClientKey {
		t.Fatalf("err = %v, want %v", err, ErrMissingClientKey)
	}
}

func TestServiceDefaultsTextKind(t *testing.T) {
	repo := &captureRepo{}
	svc := NewService(repo, nil)

	_, err := svc.Send(context.Background(), SendMessageInput{
		ConversationID:  1,
		SenderID:        2,
		ClientMessageID: "client-1",
		Body:            "hello",
	})
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if repo.in.Kind != MessageKindText {
		t.Fatalf("Kind = %q, want text", repo.in.Kind)
	}
}
