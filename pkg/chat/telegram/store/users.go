package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/user"
)

func (s *Store) Users(x context.Context) ([]*user.User, error) {
	var result []*user.User

	return result, s.database.WithContext(x).
		Order("name").
		Find(&result).Error
}
