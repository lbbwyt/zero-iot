package gateway

type Transport interface {
	Listen() error
	Close() error
}

// RawMessage 网关上行的消息
type RawMessage struct {
	Network string // "mqtt", "tcp"
	Product string // 产品 Key
	Device  string // 设备名
	Payload []byte
}
