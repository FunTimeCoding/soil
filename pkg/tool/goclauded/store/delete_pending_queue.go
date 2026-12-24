package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Store) DeletePendingQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	kind string,
) error {
	condition, arguments := sessionKeyMatch(sessionIdentifier, callsign)

	return s.database.WithContext(x).Where(
		condition,
		arguments...,
	).Where(
		"kind = ? AND consume_time IS NULL",
		kind,
	).Delete(queue.Stub()).Error
}
