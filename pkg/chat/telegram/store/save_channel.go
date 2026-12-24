package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
)

func (s *Store) SaveChannel(
	x context.Context,
	identifier int64,
	name string,
) error {
	h := channel.Stub()
	h.Name = name
	h.Identifier = identifier

	return s.database.WithContext(x).
		Where("identifier = ?", identifier).
		FirstOrCreate(h).Error
}
