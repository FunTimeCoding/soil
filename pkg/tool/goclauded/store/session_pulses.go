package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Store) SessionPulses(sessionIdentifier string) ([]pulse.Pulse, error) {
	var result []pulse.Pulse

	return result, s.database.Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Order(
		constant.CreateTimeColumn,
	).Find(
		&result,
	).Error
}
