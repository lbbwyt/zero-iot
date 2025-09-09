package model

import (
	"database/sql/driver"
	"encoding/json"
)

// JSON[T] 泛型版，任何可 JSON 序列化的类型都能用
type JSON[T any] struct {
	Data T
}

// Scan 实现 sql.Scanner
func (j *JSON[T]) Scan(v interface{}) error {
	if v == nil {
		return nil
	}
	return json.Unmarshal(v.([]byte), &j.Data)
}

// Value 实现 driver.Valuer
func (j JSON[T]) Value() (driver.Value, error) {
	return json.Marshal(j.Data)
}

// 取原始数据，方便业务层直接读
func (j JSON[T]) String() string { b, _ := json.Marshal(j.Data); return string(b) }
