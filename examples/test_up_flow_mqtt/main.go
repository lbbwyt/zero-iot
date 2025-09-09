package main

import (
	"flag"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"time"
	"zeroiot/conf"
	"zeroiot/internal/consumer/redis_consumer"
	"zeroiot/internal/dao"
	"zeroiot/internal/gateway"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/service"
	"zeroiot/pkg/db"
)

var (
	flagConf string
)

func init() {
	flag.StringVar(&flagConf, "c", "./etc/config.yaml", "config path, eg: -conf config.yaml")
}

func main() {
	flag.Parse()
	err := conf.Init(flagConf)
	if err != nil {
		panic(err)
	}

	database, _, err := db.NewData(conf.GConfig)
	if err != nil {
		panic(err)
	}

	producService := service.NewProductService(dao.NewProductDao(database))

	var (
		opts *mqtt.ClientOptions
	)

	// 1. mqtt gateway
	opts = mqtt.NewClientOptions().
		AddBroker(conf.GConfig.Mqtt.Addr). // 公共测试代理
		SetClientID("go-mqtt-demo-" + time.Now().Format("060102150405")).
		SetUsername(conf.GConfig.Mqtt.UserName). // 无账号可留空
		SetPassword(conf.GConfig.Mqtt.Password).
		SetKeepAlive(60 * time.Second).
		SetPingTimeout(5 * time.Second).
		SetCleanSession(true). // 不保留离线会话
		SetAutoReconnect(true)

	mqttGateway := gateway.NewMqttTransport(opts, producService)
	go mqttGateway.Listen() //启动网关
	go deviceSimulate()     // 模拟设备上报

	redisConsumer := redis_consumer.NewRedisConsumer(database, producService)
	redisConsumer.Consume(message_bus.UpSubAllTopic)

}
