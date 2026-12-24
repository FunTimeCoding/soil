package store

import (
	"context"
	"gorm.io/gorm"
)

func (s *Store) Database(x context.Context) *gorm.DB {
	return s.database.WithContext(x)
}
