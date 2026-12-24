package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) StaleCallsignSessions(
	x context.Context,
	cutoff time.Time,
) ([]session.Session, error) {
	var result []session.Session

	return result, s.database.WithContext(x).Where(
		"callsign IS NOT NULL AND callsign != '' AND last_seen < ?",
		cutoff,
	).Find(&result).Error
}
