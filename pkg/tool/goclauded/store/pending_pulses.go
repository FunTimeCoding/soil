package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
)

func (s *Store) PendingPulses(x context.Context, sessionIdentifier string) ([]pulse.Pulse, error) {
	var result []pulse.Pulse

	if e := s.database.WithContext(x).Where(
		"session_identifier = ? AND from_name = '' AND consumed = ?",
		sessionIdentifier,
		false,
	).Order(constant.CreateTimeColumn).Find(&result).Error; e != nil {
		return nil, e
	}

	if len(result) > 0 {
		if e := s.database.WithContext(x).Model(pulse.Stub()).Where(
			"session_identifier = ? AND from_name = '' AND consumed = ?",
			sessionIdentifier,
			false,
		).Update("consumed", true).Error; e != nil {
			return nil, e
		}
	}

	return result, nil
}
