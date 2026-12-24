package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (s *Store) Seeds(x context.Context) ([]seed.Seed, error) {
	var result []seed.Seed

	return result, s.database.WithContext(x).Order("position").Find(&result).Error
}
