package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) PushEntry(x context.Context, e *queue.Entry) error {
	return s.database.WithContext(x).Create(e).Error
}
