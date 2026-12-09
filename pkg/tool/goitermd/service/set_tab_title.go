package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) SetTabTitle(
	x context.Context,
	tabIdentifier string,
	title string,
) error {
	if title == "" {
		return validation.New("title is required")
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.SetTabTitle(y, tabIdentifier, title)
		},
	)
}
