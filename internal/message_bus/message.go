package message_bus

import (
	"encoding/json"
	"strings"
	"time"
)

// Message 统一结构, 用于在消息总线中传递
type Message struct {
	ID          string      `json:"id"` // uuid
	MessageType MessageType `json:"message_type"`
	Topic       string      `json:"topic"`
	Payload     interface{} `json:"payload"`
	TS          time.Time   `json:"ts"`
}

func (m *Message) ToJsonString() string {
	bs, _ := json.Marshal(m)
	return string(bs)
}

func (m *Message) FromJsonString(s string) error {
	return json.Unmarshal([]byte(s), m)
}

type MessageType string

const (
	MessageTypeOnline = "online"
	MessageTypeUp     = "up"

	MessageTypeUnknown = ""
)

func GetMessageType(topic string) MessageType {
	if strings.HasSuffix(topic, MessageTypeUp) {
		return MessageTypeUp
	}

	if strings.HasSuffix(topic, MessageTypeOnline) {
		return MessageTypeOnline
	}
	return MessageTypeUnknown
}
