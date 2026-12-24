package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Store) Update(x context.Context, v *entry.Entry) error {
	if e := s.database.WithContext(x).Save(v).Error; e != nil {
		return fmt.Errorf("update entry: %w", e)
	}

	return nil
}
