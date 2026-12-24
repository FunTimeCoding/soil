package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
)

func (s *Store) Delete(x context.Context, identifier uint) error {
	result := s.database.WithContext(x).Delete(entry.Stub(), identifier)

	if result.Error != nil {
		return fmt.Errorf("delete entry: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return not_found.New("entry", identifier)
	}

	return nil
}
