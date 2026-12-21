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
	return s.guard.Write(
		x,
		func(y context.Context) error {
			m, e := s.discord.Message(y, channel, identifier)

			if e != nil {
				return e
			}

			return s.discord.React(y, m, emoji)
		},
	)
}
