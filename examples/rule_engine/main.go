package main

import (
	"encoding/json"
	"os"
	"time"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/rule_engine"
)

func main() {
	bs := loadFile("./examples/rule_engine/rule01.json")
	ruleChain := &rule_engine.RuleChain{}
	err := json.Unmarshal(bs, ruleChain)
	if err != nil {
		panic(err)
	}

	engine, err := rule_engine.NewRuleEngine(ruleChain.Metadata)

	msg := rule_engine.RuleMsg{
		ID:          "test01",
		MessageType: message_bus.MessageTypeUp,
		Topic:       "/alarm/product01/device01",
		Payload:     nil,
		TS:          time.Time{},
	}
	engine.OnMsg(msg)

	for {
	}

}

// 加载文件
func loadFile(filePath string) []byte {
	buf, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	} else {
		return buf
	}
}
