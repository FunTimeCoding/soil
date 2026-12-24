package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"gorm.io/gorm"
)

func (s *Store) SendPulse(
	x context.Context,
	sessionIdentifier string,
	fromName string,
	body string,
	entry *queue.Entry,
) error {
	return s.database.WithContext(x).Transaction(
		func(t *gorm.DB) error {
			if e := t.Create(
				pulse.New(sessionIdentifier, fromName, body),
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
