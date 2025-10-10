package rule_engine

type RuleEngine struct {
	chain *Chain
}

func NewRuleEngine(meta RuleMetadata) (*RuleEngine, error) {

	c, err := NewChain(meta)
	if err != nil {
		return nil, err
	}
	return &RuleEngine{chain: c}, nil
}

func (r *RuleEngine) OnMsg(msg RuleMsg) {
	rootCtx := r.chain.NewRootContext()
	rootCtx.OnMsg(msg)
}
