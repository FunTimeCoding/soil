package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) ReleaseHeldCruise(x context.Context, sessionIdentifier string) (int64, error) {
	result := s.database.WithContext(x).Model(queue.Stub()).Where(
		"session_identifier = ? AND kind IN ? AND immediate = ? AND consume_time IS NULL",
		sessionIdentifier,
		constant.CruiseKinds,
		false,
	).Updates(
		map[string]any{
			constant.Immediate:      true,
			"promote_time":          s.clock(),
			constant.ReleasedColumn: true,
		},
	)

	return result.RowsAffected, result.Error
}
