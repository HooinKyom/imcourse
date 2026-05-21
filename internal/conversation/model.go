package conversation

import "time"

type Type string

const (
	TypeDirect Type = "direct"
	TypeGroup  Type = "group"
)

type Conversation struct {
	ID        int64
	Type      Type
	Title     string
	OwnerID   int64
	CreatedAt time.Time
}

type CreateInput struct {
	Type      Type
	Title     string
	CreatorID int64
	MemberIDs []int64
}
