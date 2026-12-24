package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Store) Add(x context.Context, v *entry.Entry) error {
	if e := s.database.WithContext(x).Create(v).Error; e != nil {
		return fmt.Errorf("create entry: %w", e)
	}

	return nil
}
