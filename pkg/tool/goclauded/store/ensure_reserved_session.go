package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/ensure_result"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) EnsureReservedSession(
	x context.Context,
	identifier string,
	reserved string,
) (*ensure_result.Result, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var i session.Session
	result := s.database.WithContext(x).Where("identifier = ?", identifier).Limit(
		1,
	).Find(
		&i,
	)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected > 0 {
		previousLastSeen := i.LastSeen

		if e := s.database.WithContext(x).Model(&i).Updates(
			map[string]any{
				"last_seen":                s.clock(),
				"turn_count":               i.TurnCount + 1,
				constant.TimeoutKindColumn: "",
				"close_time":               nil,
				"closed_reason":            "",
			},
		).Error; e != nil {
			return nil, e
		}

		return ensure_result.NewExisting(
			i.CallsignValue(),
			previousLastSeen,
		), nil
	}

	name, e := s.newSessionName(x, reserved)

	if e != nil {
		return nil, e
	}

	if name == "" {
		return ensure_result.Stub(), nil
	}

	if f := s.database.WithContext(x).Create(
		session.NewRegistered(identifier, name, s.clock()),
	).Error; f != nil {
		return nil, f
	}

	return ensure_result.New(name), nil
}
