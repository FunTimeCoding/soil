package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) HeldCruiseSessions(x context.Context) ([]string, error) {
	var result []string

	return result, s.database.WithContext(x).Model(queue.Stub()).Where(
		"kind IN ? AND immediate = ? AND consume_time IS NULL",
		constant.CruiseKinds,
		false,
	).Distinct().Pluck("session_identifier", &result).Error
}
