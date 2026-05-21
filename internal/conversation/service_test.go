package conversation

import (
	"context"
	"testing"
)

type fakeStore struct {
	in CreateInput
}

func (s *fakeStore) Create(ctx context.Context, in CreateInput) (Conversation, error) {
	_ = ctx
	s.in = in
	return Conversation{ID: 1, Type: in.Type, Title: in.Title, OwnerID: in.CreatorID}, nil
}

func (s *fakeStore) IsMember(context.Context, int64, int64) (bool, error) {
	return true, nil
}

func TestCreateDirectRequiresTwoMembersIncludingCreator(t *testing.T) {
	svc := NewService(&fakeStore{})
	_, err := svc.Create(context.Background(), CreateInput{Type: TypeDirect, CreatorID: 1})
	if err != ErrInvalidMembers {
		t.Fatalf("err = %v, want %v", err, ErrInvalidMembers)
	}
}

func TestCreateAddsCreatorToMembers(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)
	_, err := svc.Create(context.Background(), CreateInput{Type: TypeGroup, CreatorID: 1, MemberIDs: []int64{2}})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if len(store.in.MemberIDs) != 2 {
		t.Fatalf("members = %+v, want creator plus requested member", store.in.MemberIDs)
	}
}
