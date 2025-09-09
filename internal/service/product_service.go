package service

import (
	"context"
	"zeroiot/internal/dao"
	"zeroiot/internal/model"
)

type ProductService struct {
	dao *dao.ProductDao
}

func NewProductService(d *dao.ProductDao) *ProductService {
	return &ProductService{dao: d}
}

func (s *ProductService) Save(p *model.Product) error {
	return s.dao.Save(context.Background(), p)
}

func (s *ProductService) FindByKey(key string) *model.Product {
	return s.dao.FindByKey(key)
}
