package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"gorm.io/gorm"
)

func (s *Store) SendMessage(
	x context.Context,
	sender string,
	recipient string,
	body string,
	entries []*queue.Entry,
) (*message.Message, error) {
	result := message.New(sender, recipient, body)
	result.CreateTime = s.clock()

	return result, s.database.WithContext(x).Transaction(
		func(t *gorm.DB) error {
			if e := t.Create(result).Error; e != nil {
				return e
			}

			for _, v := range entries {
				v.MessageIdentifier = new(result.Identifier)

				if f := t.Create(v).Error; f != nil {
					return f
				}
			}

			return nil
		},
	)
}
