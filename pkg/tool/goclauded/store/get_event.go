package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Store) GetEvent(x context.Context, identifier uint) (*event.Event, error) {
	var v event.Event
	result := s.database.WithContext(x).Where("identifier = ?", identifier).Limit(
		1,
	).Find(
		&v,
	)

	if result.Error != nil || result.RowsAffected == 0 {
		return nil, result.Error
	}

	metadata, e := s.EventMetadata(x, []uint{identifier})

	if e != nil {
		return nil, e
	}

	v.Metadata = metadata[identifier]

	return &v, nil
}
