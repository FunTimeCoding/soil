package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) PlaybackCommand(
	x context.Context,
	sessionIdentifier string,
	command string,
	seekPositionTicks int64,
) error {
	if sessionIdentifier == "" {
		return validation.New("session_id is required")
	}

	if command == "" {
		return validation.New("command is required")
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.PlaybackCommand(
				y,
				sessionIdentifier,
				command,
				seekPositionTicks,
			)
		},
	)
}
