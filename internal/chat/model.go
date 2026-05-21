package chat

import (
	"encoding/json"
	"time"
)

type Conversation struct {
	ID        int64
	Title     string
	CreatedAt time.Time
}

type Message struct {
	ID              int64
	ConversationID  int64
	SenderID        int64
	ClientMessageID string
	Sequence        int64
	Kind            MessageKind
	Body            string
	BodyJSON        json.RawMessage
	CreatedAt       time.Time
}

type SendMessageInput struct {
	ConversationID  int64
	SenderID        int64
	ClientMessageID string
	Kind            MessageKind
	Body            string
	BodyJSON        json.RawMessage
}

type MessageKind string

const (
	MessageKindText   MessageKind = "text"
	MessageKindImage  MessageKind = "image"
	MessageKindSystem MessageKind = "system"
	MessageKindCustom MessageKind = "custom"
)

func (k MessageKind) Valid() bool {
	switch k {
	case MessageKindText, MessageKindImage, MessageKindSystem, MessageKindCustom:
		return true
	default:
		return false
	}
}
