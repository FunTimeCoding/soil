package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/user"
)

func (s *Store) SaveUser(
	x context.Context,
	identifier int64,
	name string,
) error {
	u := user.Stub()
	u.Name = name
	u.Identifier = identifier

	return s.database.WithContext(x).
		Where("identifier = ?", identifier).
		FirstOrCreate(u).Error
}
