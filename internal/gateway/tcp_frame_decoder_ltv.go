package gateway

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"zeroiot/pkg/utils"
)

//| 字段        | 长度  | 说明                            |
//| --------- | --- | ----------------------------- |
//| `Lead`    | 2 B | 固定 0x55 0xAA                  |
//| `Len`     | 2 B | Payload长度，大端      |
//| `Cmd`     | 1 B | 命令字，如 0x01 上报数据               |
//| `Payload` | N B | 业务数据                          |
//| `CRC16`   | 2 B | 从 Len 到 Payload 的 CRC16-CCITT |

// FrameDecoder 读取一个完整 LTV 帧
type FrameDecoder struct {
	buf bytes.Buffer
}

func (d *FrameDecoder) Feed(b []byte) [][]byte {

	d.buf.Write(b)
	var frames [][]byte
	for d.buf.Len() >= 4 {
		// 先偷看前 4 字节
		head := d.buf.Bytes()[:4]
		if head[0] != 0x55 || head[1] != 0xAA {
			d.buf.ReadByte() // 丢弃 1 字节继续找头
			continue
		}
		payloadLen := binary.BigEndian.Uint16(head[2:4]) //length 为 cmd + payload 的长度
		total := 2 + 2 + int(payloadLen) + 2             // 含 lead + crc
		if d.buf.Len() < total {
			return frames // 半包，等下次
		}
		frame := make([]byte, total)

		copy(frame, d.buf.Next(total))

		fmt.Println(hex.EncodeToString(frame))

		if utils.CRC16_CCITT_FALSE(frame[2:total-2]) != binary.BigEndian.Uint16(frame[total-2:]) {
			continue // CRC 错误，丢弃
		}
		frames = append(frames, frame)
	}
	return frames
}

//55aa00210241313233343520205431323334353637504b3030303120202020202020202020df52
