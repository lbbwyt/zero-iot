package gateway

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	log "github.com/sirupsen/logrus"
	"strings"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/protocol"
	"zeroiot/internal/service"
)

type MqttTransport struct {
	cli            mqtt.Client
	productService *service.ProductService
}

func NewMqttTransport(opts *mqtt.ClientOptions, productService *service.ProductService) *MqttTransport {
	t := &MqttTransport{cli: mqtt.NewClient(opts), productService: productService}
	return t
}

// Listen 上行topic：  iot/{productKey}/{deviceName}/up, 通过可以productKey， 找到对应的codec， 来解码

func (m *MqttTransport) Listen() error {
	if token := m.cli.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}

	//订阅上行消息， topic: "iot/+/+/up"
	m.cli.Subscribe(message_bus.UpSubAllTopic, 1, func(c mqtt.Client, msg mqtt.Message) {

		log.Infof("recv message from mqtt server: 【%s】", msg.Topic())

		parts := strings.Split(msg.Topic(), "/")
		m.handler(&RawMessage{
			Network: "mqtt",
			Product: parts[1],
			Device:  parts[2],
			Payload: msg.Payload(),
		})
	})
	return nil
}

func (m *MqttTransport) Close() error {
	m.cli.Disconnect(250)
	return nil
}

func (m *MqttTransport) handler(rawMsg *RawMessage) {
	productKey := rawMsg.Product
	deviceId := rawMsg.Device

	topic := fmt.Sprintf(message_bus.UpPubTopic, productKey, deviceId)

	ma := make(map[string]interface{})
	productInfo := m.productService.FindByKey(productKey)
	if productInfo == nil {
		log.Warnf("product not exist， product:%s", productKey)
		return
	}
	codec, ok := protocol.GetProtocol(productInfo.ProtocolId)
	if !ok {
		log.Warnf("codec does not exist， product:%s, protocol:%s", productKey, productInfo.ProtocolId)
		return
	}

	ma, err := codec.Decode(rawMsg.Payload)
	if err != nil {
		log.Errorf("decode err : %s ", err.Error())
		return
	}
	message_bus.Publish(topic, ma)
}
