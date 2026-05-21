package conversation

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalidConversationType = errors.New("invalid conversation type")
	ErrInvalidMembers          = errors.New("invalid conversation members")
	ErrDuplicateMember         = errors.New("duplicate conversation member")
)

type Store interface {
	Create(ctx context.Context, in CreateInput) (Conversation, error)
	IsMember(ctx context.Context, conversationID, userID int64) (bool, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Conversation, error) {
	if in.Type == "" {
		in.Type = TypeGroup
	}
	if in.Type != TypeDirect && in.Type != TypeGroup {
		return Conversation{}, ErrInvalidConversationType
	}
	members := uniqueMembers(append(in.MemberIDs, in.CreatorID))
	if len(members) != len(in.MemberIDs)+1 {
		return Conversation{}, ErrDuplicateMember
	}
	if in.Type == TypeDirect && len(members) != 2 {
		return Conversation{}, ErrInvalidMembers
	}
	if in.Type == TypeGroup && len(members) < 2 {
		return Conversation{}, ErrInvalidMembers
	}
	in.MemberIDs = members
	in.Title = strings.TrimSpace(in.Title)
	return s.store.Create(ctx, in)
}

func (s *Service) IsMember(ctx context.Context, conversationID, userID int64) (bool, error) {
	return s.store.IsMember(ctx, conversationID, userID)
}

func uniqueMembers(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
