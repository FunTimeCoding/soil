package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) User(
	x context.Context,
	q *user_query.Query,
) (*model.User, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*model.User, error) {
			return s.mattermost.User(y, q)
		},
	)
}
