package protocol

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"os"
	"path/filepath"
	"plugin"
	"strings"
	"zeroiot/conf"
)

// Codec 同时服务「上行解码」与「下行编码」
type Codec interface {
	// Decode 设备 → 云：把原始字节解析成 map[string]interface{}
	Decode([]byte) (map[string]interface{}, error)
	// Encode 云 → 设备：把 map 编码成原始字节
	Encode(map[string]interface{}) ([]byte, error)
	// Name 名称，用于产品元数据里绑定
	Name() string
}

var (
	codecMap = map[string]Codec{}
)

func RegisterProtocol(protocolId string, codec Codec) {
	codecMap[protocolId] = codec
}

func GetProtocol(protocolId string) (Codec, bool) {
	if v, ok := codecMap[protocolId]; ok {
		return v, true
	}
	return nil, false
}

func init() {
	jsonCodec := &JSONCodec{}
	byteCodec := &BinaryCodecExample{}
	fmt.Println("************************init json Codec************************")
	// 默认注册json 编解码器
	RegisterProtocol(jsonCodec.Name(), jsonCodec)

	fmt.Println("************************init byte Codec************************")
	RegisterProtocol(byteCodec.Name(), byteCodec)

	fmt.Println("************************load codec plugin************************")
	// todo 暂未测试，  后续实现用户可以通过web上传协议对应的so文件到服务器， 激活后， 加载并进行注册
	dir := conf.GConfig.Codec.Path
	if dir != "" {
		entries, err := os.ReadDir(dir) // 仅当前目录
		if err != nil {
			log.Errorf("load codec plugin error: 【%s】, dir: %s", err.Error(), dir)
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				continue // 跳过子目录
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".so") {
				continue // 只处理 .so
			}
			c, err := loadOne(filepath.Join(dir, name))
			if err != nil {
				log.Errorf("load codec plugin error: 【%s】, dir: %s", err.Error(), dir)
				continue
			}
			RegisterProtocol(c.Name(), c)
		}

	}

}

// 加载单个 .so
func loadOne(fullPath string) (Codec, error) {
	p, err := plugin.Open(fullPath)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", fullPath, err)
	}
	sym, err := p.Lookup("Codec")
	if err != nil {
		return nil, fmt.Errorf("lookup Codec in %s: %w", fullPath, err)
	}
	c, ok := sym.(Codec)
	if !ok {
		return nil, fmt.Errorf("symbol is not Codec interface in %s", fullPath)
	}
	return c, nil
}
