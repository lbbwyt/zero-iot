package protocol

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"testing"
	"zeroiot/pkg/utils"
)

func TestBinaryCodecExample_Decode(t *testing.T) {

	cdc := BinaryCodecExample{}
	frame, err := hex.DecodeString("55AA0005010A00003C87EA")
	if err != nil {
		panic(err)
	}

	total := len(frame)

	fmt.Println(utils.CRC16_CCITT_FALSE(frame[2 : total-2]))
	fmt.Println(binary.BigEndian.Uint16(frame[total-2:]))

	fmt.Println(utils.CRC16_CCITT_FALSE(frame[2:total-2]) == binary.BigEndian.Uint16(frame[total-2:]))

	d, err := cdc.Decode(frame)
	if err != nil {
		panic(err)
	}
	fmt.Println(d)

}

func TestBinaryCodecExample_Decode2(t *testing.T) {
	cdc := BinaryCodecExample{}

	hexLead := "55AA"
	hexLenth := "0018"
	hexCmd := "02"
	hexDeviceId := hex.EncodeToString([]byte("A12345  "))
	hexToken := hex.EncodeToString([]byte("T123456 "))
	hexProductKey := hex.EncodeToString([]byte("7PK0001 "))
	hexStr := fmt.Sprintf("BB06")

	frame, _ := hex.DecodeString(fmt.Sprintf("%s%s%s%s%s%s%s", hexLead, hexLenth, hexCmd, hexDeviceId, hexToken, hexProductKey, hexStr))
	total := len(frame)
	fmt.Println(total)
	fmt.Println(hex.EncodeToString(frame[2 : total-2]))

	fmt.Println(utils.CRC16_CCITT_FALSE(frame[2 : total-2]))
	fmt.Println(binary.BigEndian.Uint16(frame[total-2:]))

	fmt.Println(utils.CRC16_CCITT_FALSE(frame[2:total-2]) == binary.BigEndian.Uint16(frame[total-2:]))

	d, err := cdc.Decode(frame)
	if err != nil {
		panic(err)
	}
	fmt.Println(d)
}

func TestCRC(t *testing.T) {
	data, _ := hex.DecodeString("002102413132333435202020205431323334353637504B3030303120202020202020202020")
	if got := utils.CRC16_CCITT_FALSE(data); got != 0x3E5E {
		t.Fatalf("want 0x3E5E, got 0x%04X", got)
	}
}
