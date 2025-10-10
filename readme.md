
# zeroIot物联网云平台

zeroIot 基于golang开发的极简物联网云平台, 在尽可能不依赖第三方组件（库）的前提下， 实现设备的灵活接入及持久化存储，目的方便使用者可自行二次开发。

# 核心功能： 

- gateway : 支持通过TCP 和 UDP 协议接入 
- protocol: 协议解析插件， 支持热插拔， 支持自定义协议解析插件  
- registry: 注册中心， 用户设备的会话管理  
- message_bus: 内部消息总线， gateway完成设备消息解码后，即可统一发送到消息总线， 由下游组件订阅
- consumer: 订阅消息总线中设备发送的消息， 并进行持久化或者通过规则引擎进行消息的转发，可自行扩展
- model: 产品物模型（属性，功能，事件）定义， 
- rule: 规则引擎， 用于自定义业务编排， 联动配置， 消息转发等
- web: 业务管理后台功能， 包括设备管理， 产品管理， 协议管理等(todo)

# 架构

![img.png](img.png)


# examples

1：通过mqtt进行设备接入示例：
```go
package main

import (
	"flag"
	mqtt "github.com/eclipse/paho.mqtt.golang"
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
	redisConsumer.Run()
	select {}
}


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
```

2: 通过tcp进行设备接入


main.go
```go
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



```

device_simulate.go

```go
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	log "github.com/sirupsen/logrus"
	"net"
	"time"
	"zeroiot/pkg/utils"
)
const (
	deviceID   = "A12345"
	token      = "T1234567"
	productKey = "PK0001"
	serverAddr = "127.0.0.1:8000"
	CmdLogin  = 0x02
	CmdReport = 0x01
)
func deviceSimulate() {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	// 1. 登录
	//loginPayload := []byte(deviceID + token + productKey)
	loginPayload := []byte(fmt.Sprintf("%-8s%-8s%-16s", deviceID, token, productKey))
	loginFrame, _ := Encode(CmdLogin, loginPayload)
	if _, err = conn.Write(loginFrame); err != nil {
		log.Fatal(err)
	}
	log.Println("device: login sent")

	// 2. 周期性上报温湿度
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		temp := uint16(256) // 25.6 ℃
		hum := uint16(60)   // 60 %
		payload := make([]byte, 4)
		binary.BigEndian.PutUint16(payload[0:2], temp)
		binary.BigEndian.PutUint16(payload[2:4], hum)
		reportFrame, _ := Encode(CmdReport, payload)
		if _, err = conn.Write(reportFrame); err != nil {
			log.Println("device: write error", err)
			return
		}
		//log.Printf("device: report temp=%.1f hum=%d", float64(temp)/10, hum)
	}
}

// Encode 一键编码（自动填充右空格）
func Encode(cmd byte, payload []byte) ([]byte, error) {
	// 固定帧头
	buf := new(bytes.Buffer)
	buf.Write([]byte{0x55, 0xAA})
	// 长度 = Cmd(1) + Payload(N)
	length := uint16(1 + len(payload))
	binary.Write(buf, binary.BigEndian, length)
	// Cmd + Payload
	buf.WriteByte(cmd)
	buf.Write(payload)
	// CRC16-CCITT（多项式 0x1021，初值 0xFFFF）
	crc := utils.CRC16_CCITT_FALSE(buf.Bytes()[2:]) // 不含 Lead
	binary.Write(buf, binary.BigEndian, crc)
	fmt.Println("Encode: " + hex.EncodeToString(buf.Bytes()))
	return buf.Bytes(), nil
}
```


# 规则引擎
DSL 定义： 见examples/rule_engine/rule01.json


示例代码： 
```go

package main

import (
	"encoding/json"
	"os"
	"time"
	"zeroiot/internal/message_bus"
	"zeroiot/internal/rule_engine"
)

func main() {
	bs := loadFile("./examples/rule_engine/rule01.json")
	ruleChain := &rule_engine.RuleChain{}
	err := json.Unmarshal(bs, ruleChain)
	if err != nil {
		panic(err)
	}

	engine, err := rule_engine.NewRuleEngine(ruleChain.Metadata)

	msg := rule_engine.RuleMsg{
		ID:          "test01",
		MessageType: message_bus.MessageTypeUp,
		Topic:       "/alarm/product01/device01",
		Payload:     nil,
		TS:          time.Time{},
	}
	engine.OnMsg(msg)

	for {
	}

}

// 加载文件
func loadFile(filePath string) []byte {
	buf, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	} else {
		return buf
	}
}

```

规则引擎示例执行输出：
![img_1.png](img_1.png)