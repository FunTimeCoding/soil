package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (s *Service) RecordKnownUser(
	x context.Context,
	u *signed_user.User,
) error {
	return s.store.RecordKnownUser(x, u)
}
