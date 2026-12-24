package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) UnownedQueueCallsigns(x context.Context) ([]string, error) {
	var result []string

	return result, s.database.WithContext(x).Model(queue.Stub()).Where(
		"consume_time IS NULL AND callsign NOT IN (?)",
		s.database.WithContext(x).Model(session.Stub()).Select(
			constant.Callsign,
		).Where(
			"callsign IS NOT NULL AND callsign != ''",
		),
	).Distinct().Order(constant.Callsign).Pluck(
		constant.Callsign,
		&result,
	).Error
}
