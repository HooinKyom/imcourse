package postgres

import (
	"context"

	"im-course-lab/internal/conversation"
)

type ConversationStore struct{}

func NewConversationStore() *ConversationStore {
	return &ConversationStore{}
}

func (s *ConversationStore) Create(ctx context.Context, in conversation.CreateInput) (conversation.Conversation, error) {
	_ = ctx
	_ = in
	// TODO(course): transactionally insert conversation and conversation_members.
	return conversation.Conversation{}, ErrNotImplemented
}

func (s *ConversationStore) IsMember(ctx context.Context, conversationID, userID int64) (bool, error) {
	_ = ctx
	_ = conversationID
	_ = userID
	// TODO(course): SELECT EXISTS from conversation_members.
	return false, ErrNotImplemented
}
