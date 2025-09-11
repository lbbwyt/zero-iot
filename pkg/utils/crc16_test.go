package utils

import (
	"fmt"
	"testing"
)

func TestCRC16_CCITT_FALSE(t *testing.T) {

	//55aa0005010100003c99f5
	testData := []byte("0018024131323334352020543132333435362037504b3030303120")

	fmt.Printf("测试数据: %s\n", string(testData))
	fmt.Printf("CRC16/CCITT-FALSE:    0x%04X\n", CRC16_CCITT_FALSE(testData))
	fmt.Printf("CRC16/CCITT-XMODEM:   0x%04X\n", CRC16_CCITT_XMODEM(testData))
	fmt.Printf("CRC16/CCITT-KERMIT:   0x%04X\n", CRC16_CCITT_KERMIT(testData))
	fmt.Printf("CRC16/CCITT-TABLE:    0x%04X\n", CRC16_CCITT_FALSE_TABLE(testData))

	// 预期结果:
	// CRC16/CCITT-FALSE:  0x29B1
	// CRC16/CCITT-XMODEM:  0x31C3
	// CRC16/CCITT-KERMIT:  0x2189
}
