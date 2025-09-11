package conf

import (
	"gopkg.in/yaml.v2"
	"io/ioutil"
)

/**
barco 账号服务入口
*/

type Mysql struct {
	Addr     string `yaml:"addr"`
	DB       string `yaml:"db"`
	UserName string `yaml:"username"`
	Password string `yaml:"password"`
}

type Redis struct {
	Addr         string `yaml:"addr"`
	DB           int    `yaml:"db"`
	Password     string `yaml:"password"`
	ReadTimeOut  int    `yaml:"read_timeout"`
	WriteTimeOut int    `yaml:"write_timeout"`
	KeyPrefix    string `yaml:"key_prefix"`
}

type Mqtt struct {
	Addr        string `yaml:"addr"`
	UserName    string `yaml:"username"`
	Password    string `yaml:"password"`
	KeepAlive   int64  `yaml:"keep_alive"`
	PingTimeout int64  `yaml:"ping_timeout"`
}

type Config struct {
	Debug bool `yaml:"debug"`
	Db    struct {
		Mysql Mysql `yaml:"mysql"`
		Redis Redis `yaml:"redis"`
	} `yaml:"db"`
	WebServer Web   `yaml:"http"`
	Mqtt      Mqtt  `yaml:"mqtt"`
	Codec     Codec `yaml:"codec"`
}

type Web struct {
	Port string `yaml:"port"`
}

type Codec struct {
	Path string `yaml:"path"`
}

var GConfig *Config

func Init(cfgPath string) error {
	yamlFile, err := ioutil.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	c := &Config{}
	err = yaml.Unmarshal(yamlFile, c)
	if err != nil {
		return err
	}
	GConfig = c
	return nil
}
