package protocol

import (
	"fmt"
	"testing"
)

func TestJSONCodec_Decode(t *testing.T) {
	c := &JSONCodec{}
	m, err := c.Decode([]byte("{}"))
	if err != nil {
		panic(err)
	}
	fmt.Println(m)

}
