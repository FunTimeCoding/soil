package service

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) ResolveChannel(
	x context.Context,
	identifier string,
	name string,
) (*model.Channel, error) {
	if name != "" {
		return s.TeamChannel(x, name)
	}

	return s.Channel(x, identifier)
}
