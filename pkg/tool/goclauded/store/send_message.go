package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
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

	if e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			if e := t.Create(result).Error; e != nil {
				return e
			}

			for _, v := range entries {
				stored := *v
				stored.MessageIdentifier = new(result.Identifier)

				if f := t.Create(&stored).Error; f != nil {
					return f
				}
			}

			return nil
		},
	); e != nil {
		return nil, e
	}

	return result, nil
}
