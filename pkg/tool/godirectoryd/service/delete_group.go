package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory"
)

func (s *Service) DeleteGroup(
	x context.Context,
	name string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.directory.Delete(
				y,
				directory.GroupName(s.directory.Base(), name),
			)
		},
	)
}
