package sync

import (
	"context"
	"errors"

	"im-course-lab/internal/chat"
)

var ErrNotImplemented = errors.New("TODO(course): implement this function")

type Service struct {
	repo chat.Repository
}

type Result struct {
	Messages       []chat.Message
	NextSequence   int64
	HasMore        bool
	ConversationID int64
}

func NewService(repo chat.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Pull(ctx context.Context, conversationID, afterSequence int64, limit int) (Result, error) {
	_ = ctx
	_ = conversationID
	_ = afterSequence
	_ = limit
	_ = s.repo
	// TODO(course): load limit+1 messages, set HasMore, trim to limit, and compute NextSequence.
	return Result{}, ErrNotImplemented
}
