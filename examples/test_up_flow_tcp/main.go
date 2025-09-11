package main

import (
	"flag"
	"time"
	"zeroiot/conf"
	"zeroiot/internal/consumer/redis_consumer"
	"zeroiot/internal/dao"
	"zeroiot/internal/gateway"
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

	tcpGateway := gateway.NewTcpTransport(":8000", "tcp_codec_example")
	go tcpGateway.Listen() //启动网关

	time.Sleep(time.Second * 2)

	go deviceSimulate()

	redisConsumer := redis_consumer.NewRedisConsumer(database, producService)
	redisConsumer.Run()

	select {}

}
