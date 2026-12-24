package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) UpdateTopic(
	x context.Context,
	name string,
	topic string,
	files string,
) error {
	return s.database.WithContext(x).Model(session.Stub()).Where(
		"callsign = ?",
		name,
	).Updates(
		map[string]any{
			"topic":     topic,
			"files":     files,
			"last_seen": s.clock(),
		},
	).Error
}
