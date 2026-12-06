package store

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/store"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (s *Store) RecordKnownUser(u *signed_user.User) error {
	return store.New(s.database).Record(u)
}
