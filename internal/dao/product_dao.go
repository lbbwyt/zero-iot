package dao

import (
	"context"
	"zeroiot/internal/model"
	"zeroiot/pkg/db"
)

type ProductDao struct {
	db *db.Data
}

func NewProductDao(data *db.Data) *ProductDao {
	return &ProductDao{
		db: data,
	}
}

func (d *ProductDao) Save(ctx context.Context, product *model.Product) error {
	return d.db.MysqlDB.Create(product).Error
}

func (d *ProductDao) FindByKey(key string) *model.Product {
	m := &model.Product{}
	err := d.db.MysqlDB.Where("productKey = ?", key).First(m).Error
	if err != nil {
		return nil
	}
	return m
}
