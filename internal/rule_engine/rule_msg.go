package rule_engine

import (
	"time"
	"zeroiot/internal/message_bus"
)

type RuleMsg struct {
	ID          string      `json:"id"` // uuid
	MessageType string      `json:"message_type"`
	Topic       string      `json:"topic"`
	Payload     interface{} `json:"payload"`
	TS          time.Time   `json:"ts"`
}

func (rMsg *RuleMsg) FromMessage(msg *message_bus.Message) {
	rMsg.ID = msg.ID
	rMsg.MessageType = string(msg.MessageType)
	rMsg.Payload = msg.Payload
	rMsg.Topic = msg.Topic
	rMsg.TS = msg.TS
}
