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
	if limit <= 0 {
		limit = 50
	}

	messages, err := s.repo.ListMessagesAfter(ctx, conversationID, afterSequence, limit+1)
	if err != nil {
		return Result{}, err
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}

	nextSequence := afterSequence
	if len(messages) > 0 {
		nextSequence = messages[len(messages)-1].Sequence
	}

	return Result{
		Messages:       messages,
		NextSequence:   nextSequence,
		HasMore:        hasMore,
		ConversationID: conversationID,
	}, nil
}
