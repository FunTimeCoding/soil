package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (s *Store) RemoveMissing(x context.Context, paths []string) error {
	if len(paths) == 0 {
		return s.database.WithContext(x).Where("1 = 1").Delete(seed.Stub()).Error
	}

	return s.database.WithContext(x).Where("path NOT IN ?", paths).Delete(
		seed.Stub(),
	).Error
}
