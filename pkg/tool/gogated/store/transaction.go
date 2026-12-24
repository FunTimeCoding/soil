package store

import (
	"context"
	"gorm.io/gorm"
)

func transaction(x context.Context) *gorm.DB {
	t, _ := x.Value(transactionKey{}).(*gorm.DB)

	return t
}
