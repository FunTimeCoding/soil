package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) ResolveCallsign(x context.Context, c string) (string, error) {
	var i session.Session
	result := s.database.WithContext(x).Where("callsign = ?", c).Limit(1).Find(
		&i,
	)

	if result.Error != nil {
		return "", result.Error
	}

	if result.RowsAffected == 0 {
		return "", nil
	}

	return i.Identifier, nil
}
