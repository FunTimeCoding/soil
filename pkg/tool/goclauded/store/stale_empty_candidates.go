package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) StaleEmptyCandidates(
	cutoff time.Time,
) ([]session.Session, error) {
	var result []session.Session

	return result, s.database.Where(
		"close_time IS NULL AND turn_count = 0 AND lines = 0 AND last_seen < ? AND (last_activity_time IS NULL OR last_activity_time < ?)",
		cutoff,
		cutoff,
	).Find(&result).Error
}
