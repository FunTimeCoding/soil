package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/notification"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"gorm.io/gorm"
)

func (s *Store) SendNotification(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	source string,
	body string,
	entry *queue.Entry,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			if e := t.Create(
				notification.New(sessionIdentifier, callsign, source, body),
			).Error; e != nil {
				return e
			}

			if entry == nil {
				return nil
			}

			stored := *entry

			return t.Create(&stored).Error
		},
	)
}
