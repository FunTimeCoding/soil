package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Store) EditEvent(
	x context.Context,
	identifier uint,
	value string,
) (*event.Event, error) {
	var existing event.Event

	if e := s.database.WithContext(x).Where(
		"identifier = ?",
		identifier,
	).First(&existing).Error; e != nil {
		if relational.NotFound(e) {
			return nil, not_found.New("event", identifier)
		}

		return nil, e
	}

	key := editableKey(existing.Kind)

	if e := s.UpdateEventMetadata(x, identifier, key, value); e != nil {
		return nil, e
	}

	metadata, f := s.EventMetadata(x, []uint{identifier})

	if f != nil {
		return nil, f
	}

	existing.Metadata = metadata[identifier]

	return &existing, nil
}
