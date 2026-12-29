package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event_metadata"
	"gorm.io/gorm"
)

func (s *Store) UpsertEvent(
	x context.Context,
	sessionIdentifier string,
	kind string,
	actor string,
	metadata map[string]string,
) error {
	scope := metadata[constant.Topic]

	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			var existing event.Event
			query := t.Where(
				"session_identifier = ? AND kind = ?",
				sessionIdentifier,
				kind,
			)

			if scope != "" {
				query = query.Where(
					"identifier IN (SELECT event_identifier FROM event_metadata WHERE key = ? AND value = ?)",
					constant.Topic,
					scope,
				)
			}

			result := query.Limit(1).Find(&existing)

			if result.Error != nil {
				return result.Error
			}

			if result.RowsAffected == 0 {
				record := event.New(sessionIdentifier, kind, actor)

				if e := t.Create(record).Error; e != nil {
					return e
				}

				return writeEventMetadata(t, record.Identifier, metadata)
			}

			if f := t.Model(&existing).Update("actor", actor).Error; f != nil {
				return f
			}

			if g := t.Where("event_identifier = ?", existing.Identifier).Delete(
				event_metadata.Stub(),
			).Error; g != nil {
				return g
			}

			return writeEventMetadata(t, existing.Identifier, metadata)
		},
	)
}
