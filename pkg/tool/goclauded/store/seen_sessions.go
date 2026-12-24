package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) SeenSessions(x context.Context, cutoff time.Time) ([]session.Session, error) {
	var result []session.Session

	return result, s.database.WithContext(x).Where(
		"last_seen > ? AND callsign IS NOT NULL",
		cutoff,
	).Order(constant.Callsign).Find(&result).Error
}
