package main

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"time"
	"zeroiot/conf"
	"zeroiot/internal/message_bus"
)

func deviceSimulate() {
	var (
		deviceIds = []string{"temperature-01", "temperature-02"}
	)
	// 1. mqtt gateway
	opts := mqtt.NewClientOptions().
		AddBroker(conf.GConfig.Mqtt.Addr). // 公共测试代理
		SetClientID("go-mqtt-device" + time.Now().Format("060102150405")).
		SetUsername(conf.GConfig.Mqtt.UserName). // 无账号可留空
		SetPassword(conf.GConfig.Mqtt.Password).
		SetKeepAlive(60 * time.Second).
		SetPingTimeout(5 * time.Second).
		SetCleanSession(true). // 不保留离线会话
		SetAutoReconnect(true)
	mqttClient := mqtt.NewClient(opts)
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		panic(token.Error())
	}

	for _, v := range deviceIds {

		topic := fmt.Sprintf(message_bus.UpPubTopic, "ac001", v)
		for i := 0; i < 10; i++ {
			data := map[string]interface{}{
				"temperature": 35 + i,
				"switch":      true,
			}

			payload, err := json.Marshal(data)
			if err != nil {
				panic(err)
			}

			err = mqttClient.Publish(topic, 0, false, payload).Error()
			if err != nil {
				panic(err)
			}
			time.Sleep(1 * time.Second)
		}

	}

}
