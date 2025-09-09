package redis_consumer

//Redis consumer, 订阅topic, 并从bus 中读取property和事件上报数据， 然后持久化到redis 时间序列数据库中

import (
	"context"
	"fmt"
	log "github.com/sirupsen/logrus"
	"strings"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/model"
	"zeroiot/internal/service"
	"zeroiot/pkg/db"
)

type RedisConsumer struct {
	db             *db.Data
	productService *service.ProductService
}

func NewRedisConsumer(db *db.Data, productService *service.ProductService) *RedisConsumer {
	return &RedisConsumer{
		db:             db,
		productService: productService,
	}
}

func (rc *RedisConsumer) Run() {
	go rc.consume(message_bus.UpSubAllTopic)
	go rc.consume(message_bus.OnlineSubAllTopic)
}

// Consume  topic 为： iot/+/+/up   全部
func (rc *RedisConsumer) consume(topic string) error {

	ch, err := message_bus.Subscribe(topic)
	if err != nil {
		return err
	}
	for {
		select {
		case msg := <-ch:
			rc.saveMsg(msg)
		default:

		}
	}

}

func (rc *RedisConsumer) saveMsg(msg message_bus.Message) {

	switch msg.MessageType {
	case message_bus.MessageTypeUp:
		rc.saveUpMsg(msg)
	case message_bus.MessageTypeOnline:
		rc.saveOnlineMsg(msg)
	default:
		log.Warnf("unknown Message type, Message type: %s", msg.MessageType)

	}

}

func (rc *RedisConsumer) saveUpMsg(msg message_bus.Message) {
	log.Infof("save up message: 【%s】", msg.Topic)
	parts := strings.Split(msg.Topic, "/")
	productKey := parts[1]
	deviceId := parts[2]
	productInfo := rc.productService.FindByKey(productKey)
	if productInfo == nil {
		log.Warnf("procuct info do not exists, productKey:%s", productKey)
		return
	}
	meta := productInfo.Metadata

	data := msg.Payload.(map[string]interface{})

	for _, prop := range meta.Data.Properties {
		val, ok := data[prop.Identifier]
		if !ok {
			if prop.Required {
				log.Warnf("required property do not exists, Identifier:%s", prop.Identifier)
				return
			}
			continue // 可选字段缺失跳过
		}

		// 4. 类型 & 范围校验
		if err := model.Validate(val, prop.DataType); err != nil {
			log.Warnf(" property validate error, Identifier:%s", prop.Identifier)
			return
		}
	}

	key := fmt.Sprintf("sensor:%s:%s", productKey, deviceId)

	err := rc.db.Redis.Client.HSet(context.Background(), key, msg.TS.UnixMilli(), msg.ToJsonString()).Err()
	if err != nil {
		log.Errorf(" RedisConsumer HSet error, rediskey:%s, error:%s ", key, err.Error())
	}
}

func (rc *RedisConsumer) saveOnlineMsg(msg message_bus.Message) {
	log.Infof("save online message: 【%s】", msg.Topic)
	parts := strings.Split(msg.Topic, "/")
	productKey := parts[1]
	deviceId := parts[2]
	key := fmt.Sprintf("sensor:%s:%s", productKey, deviceId)

	err := rc.db.Redis.Client.HSet(context.Background(), key, msg.TS.UnixMilli(), msg.ToJsonString()).Err()
	if err != nil {
		log.Errorf(" RedisConsumer HSet error, rediskey:%s, error:%s ", key, err.Error())
	}
}
