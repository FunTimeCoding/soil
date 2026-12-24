package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) DeleteSession(x context.Context, identifier string) error {
	return s.database.WithContext(x).Where(
		"identifier = ?",
		identifier,
	).Delete(session.Stub()).Error
}
