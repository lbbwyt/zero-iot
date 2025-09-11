package gateway

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"net"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/protocol"
	"zeroiot/internal/registry"
)

const (
	CmdLogin   = "login"
	ProductKey = "product_key"
	DeviceId   = "device_id"
)

type TcpClient struct {
	session *registry.Session
}

func (c *TcpClient) HandlerConn(m *TcpTransport) {
	codec, ok := protocol.GetProtocol(m.protocolId)
	if !ok {
		log.Warnf("codec_plugin does not exist，  ProtocolId:%s", m.protocolId)
		return
	}
	conn := c.session.Client.(net.Conn)

	// 1. 等登录帧（带超时）
	//conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	tmp := make([]byte, 1024)
	for {
		n, err := conn.Read(tmp)
		if err != nil {
			log.Errorf("Tcp gateway  conn  read error, err : %s", err.Error())
			return
		}
		frames := m.fd.Feed(tmp[:n])
		for _, fr := range frames {
			payload, err := codec.Decode(fr)
			if err != nil {
				continue // 坏包丢弃
			}

			if payload["cmd"] == CmdLogin {
				//注册包中拿productKey 和 deviceID
				productKey := payload[ProductKey].(string)
				deviceId := payload[DeviceId].(string)
				c.session.Meta.ProductKey = productKey
				c.session.Meta.DeviceId = deviceId

				//todo 校验设备合法性， （是否在平台已激活）

				registry.Online(deviceId, c.session)

				topic := fmt.Sprintf(message_bus.OnlinePubTopic, productKey, deviceId)
				message_bus.Publish(topic, payload)
				continue
			}

			if c.session.Meta.ProductKey == "" || c.session.Meta.DeviceId == "" {
				log.Warnf("tcp gataway receive unlogin packet from client :  %s", c.session.Meta.Remote)
				continue
			}

			topic := fmt.Sprintf(message_bus.UpPubTopic, c.session.Meta.ProductKey, c.session.Meta.DeviceId)
			message_bus.Publish(topic, payload)
		}
	}
}
