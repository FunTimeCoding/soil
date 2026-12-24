package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) CreateDiscovered(x context.Context, identifier string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	_, found, e := s.FindSession(x, identifier)

	if e != nil || found {
		return e
	}

	return s.database.WithContext(x).Create(
		session.NewDiscovered(identifier, s.clock()),
	).Error
}
