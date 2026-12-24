package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/fable_snapshot"
	"time"
)

func (s *Store) SaveFableSnapshot(
	x context.Context,
	percent int,
	reset string,
	resetTime *time.Time,
) error {
	return s.database.WithContext(x).Create(
		fable_snapshot.New(percent, reset, resetTime, s.clock()),
	).Error
}
