package rule_engine

type RuleChain struct {
	RuleChain RuleChainBaseInfo `json:"ruleChain"`

	Metadata RuleMetadata `json:"metadata"`
}

func (rc *RuleChain) Build() {

}

type RuleChainBaseInfo struct {
	ID string `json:"id"`

	Name string `json:"name"`

	Root bool `json:"root"`
}

type RuleMetadata struct {
	Nodes       []*RuleNodeInfo  `json:"nodes"`
	Connections []NodeConnection `json:"connections"`
}

func (r *RuleMetadata) GetRootID() string {
	var rootId string

	inDegree := make(map[string]int)
	for _, c := range r.Connections {
		inDegree[c.ToId]++
	}
	for _, n := range r.Nodes {
		if inDegree[n.Id] == 0 {
			rootId = n.Id
			break
		}
	}

	return rootId
}

type NodeConnection struct {
	FromId string `json:"fromId"`

	ToId string `json:"toId"`

	// Type 是连接类型，决定何时以及如何将消息从一个节点发送到另一个节点。它应匹配源节点类型支持的连接类型之一。
	// 例如，JS 过滤器节点可能支持两种连接类型："True" 和 "False"，表示消息是通过还是未通过过滤条件。
	Type string `json:"type"`

	// 对于可视化编辑器和文档目的很有用。
	Label string `json:"label,omitempty"`
}
