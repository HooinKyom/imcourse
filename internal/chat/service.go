package chat

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

var (
	ErrEmptyMessage     = errors.New("message body is empty")
	ErrInvalidKind      = errors.New("invalid message kind")
	ErrMissingClientKey = errors.New("client message id is required")
)

type Sender interface {
	IsMember(ctx context.Context, conversationID, userID int64) (bool, error)
}

type Service struct {
	repo       Repository
	membership Sender
}

func NewService(repo Repository, membership Sender) *Service {
	return &Service{repo: repo, membership: membership}
}

func (s *Service) Send(ctx context.Context, in SendMessageInput) (Message, error) {
	if strings.TrimSpace(in.ClientMessageID) == "" {
		return Message{}, ErrMissingClientKey
	}
	if in.Kind == "" {
		in.Kind = MessageKindText
	}
	if !in.Kind.Valid() {
		return Message{}, ErrInvalidKind
	}
	if in.Kind == MessageKindText && strings.TrimSpace(in.Body) == "" {
		return Message{}, ErrEmptyMessage
	}
	if len(in.BodyJSON) == 0 {
		in.BodyJSON = json.RawMessage(`{}`)
	}
	if s.membership != nil {
		ok, err := s.membership.IsMember(ctx, in.ConversationID, in.SenderID)
		if err != nil {
			return Message{}, err
		}
		if !ok {
			return Message{}, errors.New("sender is not a conversation member")
		}
	}
	// TODO(course): add idempotency lookup before writing, or implement it inside Repository.SendMessage.
	return s.repo.SendMessage(ctx, in)
}
