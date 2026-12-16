package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
)

func (s *Service) DeleteUser(
	x context.Context,
	account string,
) error {
	return s.guard.Write(
		x,
		func(y context.Context) error {
			return s.directory.Delete(
				y,
				directory.UserName(s.directory.Base(), account),
			)
		},
	)
}
