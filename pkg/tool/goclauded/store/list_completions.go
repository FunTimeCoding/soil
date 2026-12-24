package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) ListCompletions(x context.Context) ([]completion.Completion, error) {
	var result []completion.Completion
	e := s.database.WithContext(x).Order("create_time ASC").Find(&result).Error

	return result, e
}
