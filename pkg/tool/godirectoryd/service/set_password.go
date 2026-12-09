package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
)

func (s *Service) SetPassword(
	x context.Context,
	account string,
	password string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.SetPassword(
				y,
				directory.UserName(s.directory.Base(), account),
				password,
			)
		},
	)
}
