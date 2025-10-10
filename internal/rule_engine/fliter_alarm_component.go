package rule_engine

import (
	"context"
	"encoding/json"
	"fmt"
	log "github.com/sirupsen/logrus"
	"strings"
)

type FilterAlarmComp struct{}

func (FilterAlarmComp) Execute(ctx context.Context, msg RuleMsg, configuration Configuration) (RuleMsg, error) {
	bs, _ := json.Marshal(configuration)
	log.Infof("Filter Alarm Component Executes with confiuration: %s", string(bs))
	if strings.Contains(msg.Topic, "alarm") {

		return msg, nil
	}
	return msg, fmt.Errorf("not alarm msg")
}
