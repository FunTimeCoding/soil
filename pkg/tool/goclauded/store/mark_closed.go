package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) MarkClosed(
	x context.Context,
	identifier string,
	reason string,
) error {
	closed := s.clock()

	return s.database.WithContext(x).Model(session.Stub()).Where(
		"identifier = ?",
		identifier,
	).Updates(
		map[string]any{"close_time": &closed, "closed_reason": reason},
	).Error
}
