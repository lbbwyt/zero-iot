package model

import (
	"gorm.io/gorm"
	"time"
)

type Product struct {
	BaseModel
	ProductKey        string      `json:"productKey"               description:"产品标识" gorm:"column:productKey"`
	Name              string      `json:"name"              description:"产品名称" gorm:"column:name"`
	TransportProtocol string      `json:"transportProtocol" description:"传输协议: MQTT,COAP,UDP" gorm:"column:transportProtocol"`
	ProtocolId        string      `json:"protocolId"        description:"协议id" gorm:"column:protocolId"`
	DeviceType        string      `json:"deviceType"        description:"设备类型: 网关，设备，子设备" gorm:"column:deviceType"`
	Metadata          JSON[*Meta] `json:"metadata"          description:"物模型" gorm:"column:metadata"`
}

type BaseModel struct {
	ID        uint           `gorm:"primaryKey;autoIncrement;" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Product) TableName() string {
	return "product"
}
