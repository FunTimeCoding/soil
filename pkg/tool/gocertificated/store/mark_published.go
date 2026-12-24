package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"time"
)

func (s *Store) MarkPublished(
	x context.Context,
	serial []string,
	moment time.Time,
) error {
	if len(serial) == 0 {
		return nil
	}

	return s.database.WithContext(x).
		Model(record.Stub()).
		Where("serial IN ?", serial).
		Update("published_at", moment).Error
}
