package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event_metadata"
)

func (s *Store) EventMetadata(x context.Context, identifiers []uint) (map[uint]map[string]string, error) {
	if len(identifiers) == 0 {
		return nil, nil
	}

	var rows []event_metadata.EventMetadata

	if e := s.database.WithContext(x).Where(
		"event_identifier IN ?",
		identifiers,
	).
		Find(&rows).Error; e != nil {
		return nil, e
	}

	result := map[uint]map[string]string{}

	for _, row := range rows {
		if result[row.EventIdentifier] == nil {
			result[row.EventIdentifier] = map[string]string{}
		}

		result[row.EventIdentifier][row.Key] = row.Value
	}

	return result, nil
}
