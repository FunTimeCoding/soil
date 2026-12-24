package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) UnenrichedSessions(x context.Context) ([]session.Session, error) {
	var result []session.Session
	e := s.database.WithContext(x).
		Where(
			"slug = '' OR slug IS NULL OR callsign IS NOT NULL OR start_time IS NULL OR start_time = ''",
		).
		Find(&result).Error

	return result, e
}
