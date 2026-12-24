package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/impression_outbox"
	"time"
)

func (s *Store) QueueImpression(
	x context.Context,
	source string,
	content string,
	captureTime time.Time,
) error {
	return s.database.WithContext(x).Create(
		impression_outbox.New(source, content, captureTime),
	).Error
}
