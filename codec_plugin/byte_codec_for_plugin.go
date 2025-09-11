package codec_plugin

import (
	"bytes"
	"encoding/binary"
	"zeroiot/internal/protocol"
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
//| `Len`     | 2 B | 后续（Cmd+Payload）长度，大端      |
//| `Cmd`     | 1 B | 命令字，如 0x01 上报数据               |
//| `Payload` | 4 B | 业务数据                          |
//| `CRC16`   | 2 B | 从 Len 到 Payload 的 CRC16-CCITT |

type LTVTestCodec struct {
}

func (lc *LTVTestCodec) Decode(frame []byte) (map[string]interface{}, error) {
	cmd := frame[4]
	switch int(cmd) {
	case cmdLogin:
		// 登录帧固定格式
		deviceID := string(bytes.TrimSpace(frame[5:7]))   // 2B → 去空格
		productKey := string(bytes.TrimSpace(frame[7:9])) // 2B → 去空格
		return map[string]interface{}{
			Cmd:        "login",
			ProductKey: productKey,
			DeviceId:   deviceID,
		}, nil

	case cmdUP:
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
		return map[string]interface{}{}, nil
	}

	return nil, nil
}

// Encode 云 → 设备：把 map 编码成原始字节
func (lc *LTVTestCodec) Encode(map[string]interface{}) ([]byte, error) {

	return nil, nil
}

// Name 名称，用于产品元数据里绑定
func (lc *LTVTestCodec) Name() string {
	return "tcp.ltv.test"
}

var Codec protocol.Codec = &LTVTestCodec{}
