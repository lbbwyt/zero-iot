package rule_engine

import (
	"context"
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	log "github.com/sirupsen/logrus"
	"time"
)

type MqttClientComponent struct {
	client mqtt.Client
}

func (mc MqttClientComponent) Execute(ctx context.Context, msg RuleMsg, configuration Configuration) (RuleMsg, error) {
	bs, _ := json.Marshal(configuration)
	log.Infof("Mqtt client Component Executes with confiuration: %s", string(bs))
	if mc.client == nil {
		c, err := newMqttClientWithConfiguration(configuration)
		if err != nil {
			return msg, fmt.Errorf("mqtt client connect error, %s", err.Error())
		}

		mc.client = c
	}
	topic := configuration["topic"].(string)

	payload, err := json.Marshal(msg)
	if err != nil {
		return msg, fmt.Errorf("mqtt client publish msg error, %s", err.Error())
	}

	err = mc.client.Publish(topic, 0, false, payload).Error()
	if err != nil {
		log.Errorf("mqtt client component publish error, err : %s", err.Error())
		return msg, fmt.Errorf("mqtt client publish msg error, %s", err.Error())
	}
	return msg, nil
}

func newMqttClientWithConfiguration(configuration Configuration) (mqtt.Client, error) {

	addr := configuration["addr"].(string)
	userName := configuration["userName"].(string)
	password := configuration["password"].(string)

	// 1. mqtt gateway
	opts := mqtt.NewClientOptions().
		AddBroker(addr). // 公共测试代理
		SetClientID("go-mqtt-device" + time.Now().Format("060102150405")).
		SetUsername(userName). // 无账号可留空
		SetPassword(password).
		SetKeepAlive(60 * time.Second).
		SetPingTimeout(5 * time.Second).
		SetCleanSession(true). // 不保留离线会话
		SetAutoReconnect(true)
	mqttClient := mqtt.NewClient(opts)
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}

	return mqttClient, nil

}
