package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"time"
)

func (s *Store) LiveCallsign(
	x context.Context,
	sessionIdentifier string,
	since time.Time,
) (string, error) {
	var i session.Session
	result := s.database.WithContext(x).Where(
		"identifier = ?",
		sessionIdentifier,
	).Limit(1).Find(&i)

	if result.Error != nil {
		return "", result.Error
	}

	if result.RowsAffected == 0 || i.LastPromptTime == nil {
		return "", nil
	}

	if !i.LastPromptTime.After(since) {
		return "", nil
	}

	return i.CallsignValue(), nil
}
