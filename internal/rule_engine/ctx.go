package rule_engine

import (
	"context"
)

// DefaultRuleContext 一条 DAG 的运行时上下文
type DefaultRuleContext struct {
	self    *dagNode // 当前节点
	from    *dagNode // 上游节点
	isFirst bool     // 是否首节点

	// 3. 消息与路由
	msg      RuleMsg               // 当前消息
	err      error                 // 当前异常
	outEdges map[string][]*dagNode // 当前节点的出边表（标签→下游）
	chain    *Chain
}

// Put 放回对象池
func (ctx *DefaultRuleContext) Put() {
	// 1. 只清业务数据，
	ctx.self = nil
	ctx.from = nil
	ctx.outEdges = nil
	ctx.msg = RuleMsg{}
	ctx.err = nil

	// 2. 放回池
	ctx.chain.Put(ctx)
}

// TellSuccess 沿 Success 边继续
func (ctx *DefaultRuleContext) TellSuccess(msg RuleMsg) {
	ctx.tellNext(msg, nil, "Success")
}

// TellFailure 沿 Failure 边继续
func (ctx *DefaultRuleContext) TellFailure(msg RuleMsg, err error) {
	ctx.tellNext(msg, err, "Failure")
}

// tellNext 并发唤醒所有下游
func (ctx *DefaultRuleContext) tellNext(msg RuleMsg, err error, relations ...string) {
	ctx.msg = msg
	ctx.err = err

	// 3. 查找下游
	nodes := ctx.outEdges[relations[0]]
	if len(nodes) == 0 {
		return
	}

	// 4. 并发提交子任务
	for _, node := range nodes {

		ctx.SubmitTask(func() {
			child := ctx.chain.NewNextContext(ctx, node)
			child.OnMsg(msg) // 递归进入下游
		})
	}
}

// SubmitTask 提交到 goroutine 池（简易版）
func (ctx *DefaultRuleContext) SubmitTask(fn func()) {
	go fn() // 生产可用 ants.Pool
}

// OnMsg 节点入口
func (ctx *DefaultRuleContext) OnMsg(msg RuleMsg) {
	ctx.msg = msg
	// 用户节点逻辑
	msg, err := ctx.self.executor(context.Background(), msg)

	if err != nil {
		ctx.TellFailure(msg, err)
	}
	ctx.TellSuccess(msg)
}
