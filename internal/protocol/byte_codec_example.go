package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	log "github.com/sirupsen/logrus"
)

const (
	cmdLogin = 2
	cmdUP    = 1

	ProductKey = "product_key"
	DeviceId   = "device_id"
	Token      = "token"
	Cmd        = "cmd"
)

//| 字段        | 长度  | 说明                            |
//| --------- | --- | ----------------------------- |
//| `Lead`    | 2 B | 固定 0x55 0xAA                  |
//| `Len`     | 2 B | Payload长度，大端      |
//| `Cmd`     | 1 B | 命令字，如 0x01 上报数据     0x02 登录            |
//| `Payload` | N B | 业务数据                          |
//| `CRC16`   | 2 B | 从 Len 到 Payload 的 CRC16-CCITT |

//登录帧:
////55 AA 00 21 02 41 31 32 33 34 35 20 20 20 54 31 32 33 34 35 36 37 50 4B 30 30 30 31 20 20 20 20 20 20 20 20 20 20 8A 0C
//Lead: 55 AA
//Len: 00 21   (33字节)
//Cmd: 02      (登录 )
//Payload =41 31 32 33 34 35 20 20 20 54 31 32 33 34 35 36 37 50 4B 30 30 30 31 20 20 20 20 20 20 20 20 20 20 (A12345 + T1234567 + PK0001)
//	DeviceID = A12345 (8B 补空格)
//	Token = T1234567 (8B)
//	ProductKey = PK0001 (16B 补空格)
//CRC16: 8A 0C

//上报帧:
//55 AA 00 05 01 0A 00 00 3C 3E 5E
//温度 = 25.6 ℃ → 256 × 10 = 2560 → 0x0A00
//湿度 = 60 % → 0x003C
//Payload = 4B
//Len = 1 + 4 = 5 → 0x0005
//CRC16-CCITT = 0x3E5E

type BinaryCodecExample struct{}

func (c *BinaryCodecExample) Name() string { return "tcp_codec_example" }

func (c *BinaryCodecExample) Decode(frame []byte) (map[string]interface{}, error) {

	cmd := frame[4]

	switch int(cmd) {
	case cmdLogin:
		if len(frame) < 39 {
			log.Errorf("error frame lenth, frame :%d ", len(frame))
			return map[string]interface{}{}, nil
		}
		// 登录帧固定格式
		deviceID := string(bytes.TrimSpace(frame[5:13]))    // 8B → 去空格
		token := string(bytes.TrimSpace(frame[13:21]))      // 8B → 去空格
		productKey := string(bytes.TrimSpace(frame[21:37])) // 16B → 去空格
		fmt.Printf("DeviceID: %s\nToken: %s\nProductKey: %s\n", deviceID, token, productKey)
		return map[string]interface{}{
			Cmd:        "login",
			ProductKey: productKey,
			DeviceId:   deviceID,
			Token:      token,
		}, nil

	case cmdUP:
		if len(frame) < 11 {
			log.Errorf("error frame lenth, frame :%d ", len(frame))
			return map[string]interface{}{}, nil
		}
		tempRaw := binary.BigEndian.Uint16(frame[5:7])
		humRaw := binary.BigEndian.Uint16(frame[7:9])

		temp := float64(tempRaw) / 10.0 // 协议规定 0.1 ℃/LSB
		hum := float64(humRaw)          // 协议规定 1 %/LSB

		return map[string]interface{}{
			Cmd:    "up",
			"temp": temp,
			"hum":  hum,
		}, nil

	default:
		log.Warnf("unknown cmd, cmd :%d ", int(cmd))
		return map[string]interface{}{}, nil
	}
}

func (c *BinaryCodecExample) Encode(map[string]interface{}) ([]byte, error) {
	return []byte(""), nil
}
