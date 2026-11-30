package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
)

func (s *Service) React(
	x context.Context,
	channel snowflake.ID,
	identifier snowflake.ID,
	emoji string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(context.Context) error {
			m, e := s.discord.Message(channel, identifier)

			if e != nil {
				return e
			}

			return s.discord.React(m, emoji)
		},
	)
}
