package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) FileInformation(
	x context.Context,
	identifier string,
) (*model.FileInfo, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.FileInfo, error) {
			return s.mattermost.FileInformation(y, identifier)
		},
	)
}
