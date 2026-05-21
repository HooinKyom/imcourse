package grpcclient

import "context"

type UserClient interface {
	RegisterUser(ctx context.Context, in RegisterUserInput) (RegisterUserOutput, error)
	Login(ctx context.Context, username, password string) (LoginOutput, error)
}

type ConversationClient interface {
	CreateConversation(ctx context.Context, in CreateConversationInput) (ConversationOutput, error)
	IsMember(ctx context.Context, conversationID, userID int64) (bool, error)
}

type MessageClient interface {
	SendMessage(ctx context.Context, in SendMessageInput) (MessageOutput, error)
}

type SyncClient interface {
	PullMessages(ctx context.Context, in PullMessagesInput) (PullMessagesOutput, error)
}

type RegisterUserInput struct {
	Username    string
	Password    string
	DisplayName string
}

type RegisterUserOutput struct {
	UserID      int64
	Username    string
	DisplayName string
}

type LoginOutput struct {
	AccessToken string
	UserID      int64
}

type CreateConversationInput struct {
	Type      string
	Title     string
	CreatorID int64
	MemberIDs []int64
}

type ConversationOutput struct {
	ID      int64
	Type    string
	Title   string
	OwnerID int64
}

type SendMessageInput struct {
	ConversationID  int64
	SenderID        int64
	ClientMessageID string
	Kind            string
	Body            string
	BodyJSON        []byte
}

type MessageOutput struct {
	ID             int64
	ConversationID int64
	SenderID       int64
	Sequence       int64
	Kind           string
	Body           string
}

type PullMessagesInput struct {
	ConversationID int64
	AfterSequence  int64
	Limit          int32
}

type PullMessagesOutput struct {
	Messages     []MessageOutput
	NextSequence int64
	HasMore      bool
}
