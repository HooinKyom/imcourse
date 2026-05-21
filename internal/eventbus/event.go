package eventbus

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID            int64
	AggregateType string
	AggregateID   int64
	Type          string
	Payload       json.RawMessage
	CreatedAt     time.Time
}

const (
	EventMessageCreated = "message.created"
	EventReceiptUpdated = "receipt.updated"
)
