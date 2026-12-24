package store

import (
	"context"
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
	return s.database.WithContext(x).Transaction(
		func(t *gorm.DB) error {
			if e := t.Create(
				notification.New(sessionIdentifier, callsign, source, body),
			).Error; e != nil {
				return e
			}

			if entry == nil {
				return nil
			}

			return t.Create(entry).Error
		},
	)
}
