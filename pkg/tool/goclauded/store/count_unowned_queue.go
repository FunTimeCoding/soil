package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) CountUnownedQueue(x context.Context) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(queue.Stub()).Where(
		"consume_time IS NULL AND callsign NOT IN (?)",
		s.database.WithContext(x).Model(session.Stub()).Select(
			constant.Callsign,
		).Where(
			"callsign IS NOT NULL AND callsign != ''",
		),
	).Count(&result).Error
}
