package message_bus

import (
	"fmt"
	"testing"
)

func TestTopicMatch(t *testing.T) {
	sub := "iot/+/+/up"
	pub := "iot/ac001/device001/up"
	fmt.Println(TopicMatch(sub, pub))
}
