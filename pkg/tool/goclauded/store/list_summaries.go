package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
)

func (s *Store) ListSummaries(x context.Context) ([]summary.Summary, error) {
	var result []summary.Summary
	e := s.database.WithContext(x).Find(&result).Error

	return result, e
}
