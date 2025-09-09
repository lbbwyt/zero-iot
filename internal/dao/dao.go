package dao

import (
	"github.com/google/wire"
	"zeroiot/pkg/db"
)

var ProviderSet = wire.NewSet(db.NewData, NewProductDao)
