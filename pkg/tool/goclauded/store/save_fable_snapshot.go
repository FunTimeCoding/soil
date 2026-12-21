package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/fable_snapshot"
	"time"
)

func (s *Store) SaveFableSnapshot(
	percent int,
	reset string,
	resetTime *time.Time,
) {
	errors.Panic(
		s.database.Create(
			fable_snapshot.New(percent, reset, resetTime, s.clock()),
		).Error,
	)
}
