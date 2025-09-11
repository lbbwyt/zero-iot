package utils

type CRC16Mode int

const (
	ModeCCITT_FALSE CRC16Mode = iota
	ModeXMODEM
	ModeKERMIT
)

// CRC16 计算指定模式的 CRC16 校验值
func CRC16(data []byte, mode CRC16Mode) uint16 {
	switch mode {
	case ModeCCITT_FALSE:
		return CRC16_CCITT_FALSE(data)
	case ModeXMODEM:
		return CRC16_CCITT_XMODEM(data)
	case ModeKERMIT:
		return CRC16_CCITT_KERMIT(data)
	default:
		return CRC16_CCITT_FALSE(data)
	}
}

// CRC16_CCITT_FALSE 计算 CRC16/CCITT-FALSE 校验值
// 初始值: 0xFFFF, 多项式: 0x1021, 输入输出不反转
func CRC16_CCITT_FALSE(data []byte) uint16 {
	crc := uint16(0xFFFF)

	for _, b := range data {
		crc ^= uint16(b) << 8

		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// CRC16_CCITT_XMODEM 计算 CRC16/CCITT XModem 校验值
// 初始值: 0x0000, 多项式: 0x1021, 输入输出不反转
func CRC16_CCITT_XMODEM(data []byte) uint16 {
	crc := uint16(0x0000)

	for _, b := range data {
		crc ^= uint16(b) << 8

		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}

	return crc
}

// CRC16_CCITT_KERMIT 计算 CRC16/CCITT Kermit 校验值
// 初始值: 0x0000, 多项式: 0x1021, 输入输出反转
func CRC16_CCITT_KERMIT(data []byte) uint16 {
	crc := uint16(0x0000)

	for _, b := range data {
		// 输入反转
		b = reverseByte(b)
		crc ^= uint16(b) << 8

		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}

	// 输出反转
	return reverseUint16(crc)
}

// 反转字节的位顺序
func reverseByte(b byte) byte {
	var result byte
	for i := 0; i < 8; i++ {
		result = (result << 1) | (b & 1)
		b >>= 1
	}
	return result
}

// 反转16位整数的位顺序
func reverseUint16(n uint16) uint16 {
	var result uint16
	for i := 0; i < 16; i++ {
		result = (result << 1) | (n & 1)
		n >>= 1
	}
	return result
}

// 预计算 CRC16/CCITT-FALSE 查找表
var crc16Table []uint16

func init() {
	crc16Table = make([]uint16, 256)
	for i := 0; i < 256; i++ {
		crc := uint16(i) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
		crc16Table[i] = crc
	}
}

// CRC16_CCITT_FALSE_TABLE 使用查表法计算 CRC16/CCITT-FALSE
func CRC16_CCITT_FALSE_TABLE(data []byte) uint16 {
	crc := uint16(0xFFFF)

	for _, b := range data {
		crc = (crc << 8) ^ crc16Table[byte(crc>>8)^b]
	}

	return crc
}
