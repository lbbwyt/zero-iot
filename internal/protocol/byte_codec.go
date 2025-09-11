package protocol

//南向设备帧格式（推荐 LTV 方案）
//| 字段        | 长度  | 说明                            |
//| --------- | --- | ----------------------------- |
//| `Lead`    | 2 B | 固定 0x55 0xAA                  |
//| `Len`     | 2 B | 后续（Cmd+Payload+CRC）长度，大端      |
//| `Cmd`     | 1 B | 命令字，如 0x01 上报数据               |
//| `Payload` | N B | 业务数据                          |
//| `CRC16`   | 2 B | 从 Len 到 Payload 的 CRC16-CCITT |

type LTVCodec struct {
}

func (lc *LTVCodec) Decode([]byte) (map[string]interface{}, error) {

	return nil, nil
}

// Encode 云 → 设备：把 map 编码成原始字节
func (lc *LTVCodec) Encode(map[string]interface{}) ([]byte, error) {

	return nil, nil
}

// Name 名称，用于产品元数据里绑定
func (lc *LTVCodec) Name() string {
	return "tcp.ltv"
}
