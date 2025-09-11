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

	// 1. 登录帧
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
