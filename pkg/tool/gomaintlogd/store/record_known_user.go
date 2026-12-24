package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (s *Store) RecordKnownUser(
	x context.Context,
	u *signed_user.User,
) error {
	return store.New(s.database.WithContext(x)).Record(x, u)
}
