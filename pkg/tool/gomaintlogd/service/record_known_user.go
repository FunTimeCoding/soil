package service

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (s *Service) RecordKnownUser(u *signed_user.User) error {
	return s.store.RecordKnownUser(u)
}
