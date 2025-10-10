package rule_engine

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type dagNode struct {
	*RuleNodeInfo
	Out map[string][]*dagNode // key=关系类型(True/False...)
}

func (d *dagNode) executor(ctx context.Context, msg RuleMsg) (RuleMsg, error) {

	compType := d.RuleNodeInfo.Type
	comp := LoadComponent(compType)
	if comp == nil {
		return msg, fmt.Errorf("not register this componet : %s ", compType)
	}
	return comp.Execute(ctx, msg, d.Configuration)
}

// Chain 基于DAG构建Chain的拓扑关系
type Chain struct {
	rootId   string
	dagNodes map[string]*dagNode
	pool     *sync.Pool // 对象池（给所有上下文共用）
}

func NewChain(meta RuleMetadata) (*Chain, error) {
	rootID := meta.GetRootID()
	if rootID == "" {
		return nil, errors.New("no rootID")
	}

	// 1. 索引化所有节点
	nodeMap := make(map[string]*dagNode, len(meta.Nodes))
	for _, n := range meta.Nodes {
		nodeMap[n.Id] = &dagNode{RuleNodeInfo: n, Out: make(map[string][]*dagNode)}
	}
	// 2. 建立有向边
	for _, c := range meta.Connections {
		from, ok1 := nodeMap[c.FromId]
		to, ok2 := nodeMap[c.ToId]
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("unknown node in connection: %s->%s", c.FromId, c.ToId)
		}
		from.Out[c.Type] = append(from.Out[c.Type], to)
	}

	// 3. 环检测（DFS 三色）
	color := make(map[string]byte) // 0白 1灰 2黑
	var dfs func(id string) bool   // 返回 true 表示有环
	dfs = func(id string) bool {
		if color[id] == 1 {
			return true
		}
		if color[id] == 2 {
			return false
		}
		color[id] = 1
		for _, list := range nodeMap[id].Out {
			for _, to := range list {
				if dfs(to.Id) {
					return true
				}
			}
		}
		color[id] = 2
		return false
	}

	if dfs(rootID) {
		return nil, errors.New("cycle detected")
	}

	chain := &Chain{
		rootId:   rootID,
		dagNodes: nodeMap,
	}
	chain.pool = &sync.Pool{
		New: func() interface{} {
			return &DefaultRuleContext{
				chain: chain,
			} // 第一次拿不到时新建
		},
	}

	return chain, nil

}

// Chain.NewRootContext 创建根上下文（入口）
func (c *Chain) NewRootContext() *DefaultRuleContext {
	ctx := c.pool.Get().(*DefaultRuleContext)

	ctx.self = c.dagNodes[c.rootId]
	ctx.outEdges = ctx.self.Out

	return ctx
}

// Chain.NewNextContext 创建下游上下文（内部复用）
func (c *Chain) NewNextContext(fromCtx *DefaultRuleContext, next *dagNode) *DefaultRuleContext {
	ctx := c.pool.Get().(*DefaultRuleContext)
	// 只换节点，不换链
	ctx.self = next
	ctx.from = fromCtx.self
	ctx.outEdges = next.Out
	return ctx
}

func (c *Chain) Put(ctx *DefaultRuleContext) {
	c.pool.Put(ctx)
}
