package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
)

func (s *Store) RemoveLabel(
	x context.Context,
	sessionIdentifier string,
	key string,
	value string,
) ([]string, error) {
	old, e := s.GetLabel(x, sessionIdentifier, key)

	if e != nil {
		return nil, e
	}

	return old, s.database.WithContext(x).Where(
		"session_identifier = ? AND key = ? AND value = ?",
		sessionIdentifier,
		key,
		value,
	).Delete(label.Stub()).Error
}
