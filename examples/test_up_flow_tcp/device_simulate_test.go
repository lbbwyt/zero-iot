package main

import (
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func TestEncode(t *testing.T) {

	payload := fmt.Sprintf("%-8s%-8s%-8s", deviceID, token, productKey)
	loginPayload := []byte(payload)
	loginFrame, _ := Encode(CmdLogin, loginPayload)
	hexLogin := hex.EncodeToString(loginFrame)
	fmt.Println(len(loginFrame))
	fmt.Println("Encode: " + strings.ToLower(hexLogin))

}
