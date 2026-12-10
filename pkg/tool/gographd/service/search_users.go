package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/peer"
	"strings"
)

func (s *Service) SearchUsers(
	x context.Context,
	query string,
	limit int,
) ([]*user.User, error) {
	if strings.TrimSpace(query) == "" {
		return nil, validation.New("search query is required")
	}

	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*user.User, error) {
			return s.client.Users(y, query, limit)
		},
	)
}
