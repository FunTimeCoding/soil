package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) SendText(
	x context.Context,
	identifier string,
	text string,
	enter bool,
) error {
	if text == "" {
		return validation.New("text is required")
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			if e := s.client.SendText(y, identifier, text); e != nil {
				return e
			}

			if enter {
				return s.client.SendKey(y, identifier, "enter")
			}

			return nil
		},
	)
}
