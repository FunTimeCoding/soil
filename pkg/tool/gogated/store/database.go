package store

import (
	"context"
	"gorm.io/gorm"
)

func (s *Store) database(x context.Context) *gorm.DB {
	if t := transaction(x); t != nil {
		return t.Database()
	}

	return s.mapper.WithContext(x)
}
