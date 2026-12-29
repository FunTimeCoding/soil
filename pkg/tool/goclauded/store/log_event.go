package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"gorm.io/gorm"
)

func (s *Store) LogEvent(
	x context.Context,
	sessionIdentifier string,
	kind string,
	actor string,
	metadata map[string]string,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			record := event.New(sessionIdentifier, kind, actor)

			if e := t.Create(record).Error; e != nil {
				return e
			}

			return writeEventMetadata(t, record.Identifier, metadata)
		},
	)
}
