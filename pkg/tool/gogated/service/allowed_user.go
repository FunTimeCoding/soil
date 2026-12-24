package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) AllowedUser(
	x context.Context,
	identifier string,
) (*user.User, error) {
	row, e := s.store.User(x, user_query.New().Identifier(identifier))

	if e != nil || row == nil {
		return nil, e
	}

	allowed, e := s.DirectoryAllows(x, identifier)

	if e != nil || !allowed {
		return nil, e
	}

	return row, nil
}
