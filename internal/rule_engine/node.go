package rule_engine

import "zeroiot/internal/message_bus"

type NodeConfig struct {
}

type Node interface {
	Type() string //节点类型，

	//Init 使用配置参数和规则引擎上下文初始化组件。
	Init(cfg NodeConfig) error

	OnMsg(msg message_bus.Message)
}

// RuleNodeInfo 对应dsl 中定义的nodes， 并通过nodes和connections 来构建dag 拓扑结构
type RuleNodeInfo struct {
	Id            string        `json:"id"`
	Type          string        `json:"type"`
	Name          string        `json:"name"`
	Configuration Configuration `json:"configuration"`
}

type Configuration map[string]interface{}
