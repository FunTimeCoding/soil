package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Store) SessionPulses(x context.Context, sessionIdentifier string) ([]pulse.Pulse, error) {
	var result []pulse.Pulse

	return result, s.database.WithContext(x).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Order(
		constant.CreateTimeColumn,
	).Find(
		&result,
	).Error
}
