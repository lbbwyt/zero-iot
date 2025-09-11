package service

import (
	"fmt"
	"gopkg.in/yaml.v2"
	"io/ioutil"
	"testing"
	"time"
	"zeroiot/conf"
	"zeroiot/internal/dao"
	"zeroiot/internal/model"
	"zeroiot/pkg/db"
)

func TestProductService_FindByKey(t *testing.T) {
	c, err := initCfg("../../etc/config.yaml")
	if err != nil {
		panic(err)
	}
	db, _, err := db.NewData(c)
	if err != nil {
		panic(err)
	}
	s := NewProductService(dao.NewProductDao(db))
	m := s.FindByKey("PK0001")
	fmt.Println(m.Metadata)
}

func TestProductService_Save2(t *testing.T) {
	c, err := initCfg("../../etc/config.yaml")
	if err != nil {
		panic(err)
	}
	db, _, err := db.NewData(c)
	if err != nil {
		panic(err)
	}
	s := NewProductService(dao.NewProductDao(db))

	meta := &model.Meta{
		Schema:     "https://iot.aliyun.com/schema.json",
		ProductKey: "PK0001",
		Version:    "1.0",
		Properties: []model.Property{
			{
				Identifier: "temp",
				Name:       "当前温度",
				AccessMode: "r",
				Required:   true,
				DataType: model.DataType{
					Type: "float",
					Specs: model.Specs{
						Min:  float64Ptr(-50),
						Max:  float64Ptr(100),
						Unit: "℃",
					},
				},
			},
			{
				Identifier: "hum",
				Name:       "当前湿度",
				AccessMode: "r",
				Required:   true,
				DataType: model.DataType{
					Type: "float",
					Specs: model.Specs{
						Min:  float64Ptr(0),
						Max:  float64Ptr(100),
						Unit: "℃",
					},
				},
			},
		},
		Services: []model.Service{
			{
				Identifier: "reboot",
				Name:       "重启设备",
				CallType:   "async",
				Input:      nil,
				Output:     nil,
			},
		},
		Events: []model.Event{
			{
				Identifier: "overTemp",
				Name:       "高温告警",
				Type:       "alert",
				Output: []model.Param{
					{Identifier: "temp", Name: "温度", DataType: model.DataType{Type: "float"}},
				},
			},
		},
	}

	p := &model.Product{
		BaseModel: model.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		ProductKey:        "PK0001",
		Name:              "温湿传感器",
		TransportProtocol: "TCP",
		ProtocolId:        "tcp_codec_example",
		DeviceType:        "device",
		Metadata: model.JSON[*model.Meta]{
			Data: meta,
		},
	}

	err = s.Save(p)
	if err != nil {
		panic(err)
	}

}

func TestProductService_Save(t *testing.T) {
	c, err := initCfg("../../etc/config.yaml")
	if err != nil {
		panic(err)
	}
	db, _, err := db.NewData(c)
	if err != nil {
		panic(err)
	}
	s := NewProductService(dao.NewProductDao(db))

	meta := &model.Meta{
		Schema:     "https://iot.aliyun.com/schema.json",
		ProductKey: "ac001",
		Version:    "1.0",
		Properties: []model.Property{
			{
				Identifier: "temperature",
				Name:       "当前温度",
				AccessMode: "r",
				Required:   true,
				DataType: model.DataType{
					Type: "float",
					Specs: model.Specs{
						Min:  float64Ptr(-50),
						Max:  float64Ptr(100),
						Unit: "℃",
					},
				},
			},
			{
				Identifier: "switch",
				Name:       "电源开关",
				AccessMode: "rw",
				DataType:   model.DataType{Type: "bool"},
			},
		},
		Services: []model.Service{
			{
				Identifier: "reboot",
				Name:       "重启设备",
				CallType:   "async",
				Input:      nil,
				Output:     nil,
			},
		},
		Events: []model.Event{
			{
				Identifier: "overTemp",
				Name:       "高温告警",
				Type:       "alert",
				Output: []model.Param{
					{Identifier: "temp", Name: "温度", DataType: model.DataType{Type: "float"}},
				},
			},
		},
	}

	p := &model.Product{
		BaseModel: model.BaseModel{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		ProductKey:        "ac001",
		Name:              "温度传感器",
		TransportProtocol: "MQTT",
		ProtocolId:        "json",
		DeviceType:        "device",
		Metadata: model.JSON[*model.Meta]{
			Data: meta,
		},
	}

	err = s.Save(p)
	if err != nil {
		panic(err)
	}

}

func initCfg(cfgPath string) (*conf.Config, error) {
	yamlFile, err := ioutil.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	c := &conf.Config{}
	err = yaml.Unmarshal(yamlFile, c)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func float64Ptr(v float64) *float64 {
	return &v
}
