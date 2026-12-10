package service

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) React(
	x context.Context,
	p *model.Post,
	emoji string,
) error {
	return s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.mattermost.React(y, p, emoji)
		},
	)
}
