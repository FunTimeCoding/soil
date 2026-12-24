package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"time"
)

func (s *Store) RecentCompletions(x context.Context) ([]completion.Completion, error) {
	var result []completion.Completion

	return result, s.database.WithContext(x).Where(
		"create_time > ?",
		s.clock().Add(-24*time.Hour),
	).Order("create_time DESC").Find(&result).Error
}
