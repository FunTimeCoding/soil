package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
)

func (s *Service) UserProfile(
	x context.Context,
	input string,
) (*user.User, error) {
	return s.resolveUser(x, input)
}
