package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (s *Service) Play(
	x context.Context,
	sessionIdentifier string,
	itemIdentifiers []string,
	playCommand string,
	startPositionTicks int64,
) error {
	if sessionIdentifier == "" {
		return validation.New("session_id is required")
	}

	if len(itemIdentifiers) == 0 {
		return validation.New("item_ids is required")
	}

	if playCommand == "" {
		playCommand = "PlayNow"
	}

	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.Play(
				y,
				sessionIdentifier,
				itemIdentifiers,
				playCommand,
				startPositionTicks,
			)
		},
	)
}
