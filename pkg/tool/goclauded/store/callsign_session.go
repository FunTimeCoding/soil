package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) CallsignSession(x context.Context, c string) (*session.Session, error) {
	var i session.Session
	result := s.database.WithContext(x).Where("callsign = ?", c).Limit(1).Find(
		&i,
	)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, nil
	}

	return &i, nil
}
