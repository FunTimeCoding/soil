package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tracker_state"
)

func (s *Store) DeleteTrackerState(x context.Context, identifier string) error {
	return s.database.WithContext(x).Where("identifier = ?", identifier).Delete(
		tracker_state.Stub(),
	).Error
}
