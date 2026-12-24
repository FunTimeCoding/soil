package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/user"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustUsers(x context.Context) []*user.User {
	result, e := s.Users(x)
	errors.Panic(e)

	return result
}
