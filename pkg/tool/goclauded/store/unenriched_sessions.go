package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) UnenrichedSessions() []session.Session {
	var result []session.Session
	errors.PanicOnError(
		s.database.
			Where(
				"slug = '' OR slug IS NULL OR callsign IS NOT NULL OR start_time IS NULL OR start_time = ''",
			).
			Find(&result).Error,
	)

	return result
}
