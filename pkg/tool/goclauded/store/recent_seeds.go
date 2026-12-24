package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (s *Store) RecentSeeds(x context.Context) ([]seed.Seed, error) {
	var result []seed.Seed

	return result, s.database.WithContext(x).Order("modify_time DESC").Find(
		&result,
	).Error
}
