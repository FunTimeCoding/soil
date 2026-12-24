package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Store) Count(x context.Context) (int, error) {
	var result int64

	if e := s.database.WithContext(x).Model(entry.Stub()).Count(&result).Error; e != nil {
		return 0, fmt.Errorf("count entries: %w", e)
	}

	return int(result), nil
}
