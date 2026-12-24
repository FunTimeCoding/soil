package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) consume(x context.Context, entries []queue.Entry) error {
	if len(entries) == 0 {
		return nil
	}

	identifiers := make([]uint, len(entries))

	for i, v := range entries {
		identifiers[i] = v.Identifier
	}

	return s.database.WithContext(x).Model(queue.Stub()).
		Where("identifier IN ?", identifiers).
		Where("consume_time IS NULL").
		Updates(map[string]any{"consumed": true, "consume_time": s.clock()}).
		Error
}
