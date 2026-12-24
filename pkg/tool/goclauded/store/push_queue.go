package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) PushQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	kind string,
	body string,
) error {
	return s.database.WithContext(x).Create(
		queue.New(sessionIdentifier, callsign, kind, body),
	).Error
}
