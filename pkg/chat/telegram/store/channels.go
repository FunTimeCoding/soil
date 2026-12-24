package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
)

func (s *Store) Channels(x context.Context) ([]*channel.Channel, error) {
	var result []*channel.Channel

	return result, s.database.WithContext(x).
		Order("name").
		Find(&result).Error
}
