package realtime

import (
	"context"
	"errors"

	"im-course-lab/internal/chat"
)

var ErrNotImplemented = errors.New("TODO(course): implement this function")

type ClientID string

type Event struct {
	Type    string
	Message chat.Message
}

type Hub struct {
	// TODO(course): add maps and synchronization primitives.
}

func NewHub() *Hub {
	return &Hub{}
}

func (h *Hub) Register(ctx context.Context, userID int64, clientID ClientID) (<-chan Event, func(), error) {
	_ = ctx
	_ = userID
	_ = clientID
	// TODO(course): create a buffered event channel and return a cleanup function.
	return nil, nil, ErrNotImplemented
}

func (h *Hub) Subscribe(ctx context.Context, clientID ClientID, conversationID int64) error {
	_ = ctx
	_ = clientID
	_ = conversationID
	// TODO(course): record that this client wants events for the conversation.
	return ErrNotImplemented
}

func (h *Hub) Broadcast(ctx context.Context, message chat.Message) error {
	_ = ctx
	_ = message
	// TODO(course): deliver message.new events to subscribed clients without blocking forever.
	return ErrNotImplemented
}
