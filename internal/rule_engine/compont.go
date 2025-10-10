package rule_engine

import (
	"context"
	"sync"
)

// IComponent 组件接口
type IComponent interface {
	Execute(ctx context.Context, msg RuleMsg, configuration Configuration) (RuleMsg, error)
}

var compStore = sync.Map{}

func Register(compType string, component IComponent) {
	compStore.Store(compType, component)
}

func LoadComponent(compType string) IComponent {
	n, ok := compStore.Load(compType)
	if ok {
		return n.(IComponent)
	}
	return nil
}

func init() {
	Register("filter_alarm", FilterAlarmComp{})
	Register("mqtt_client", MqttClientComponent{})
}
