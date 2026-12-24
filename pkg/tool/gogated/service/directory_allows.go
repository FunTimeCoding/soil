package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) DirectoryAllows(
	x context.Context,
	identifier string,
) (bool, error) {
	if s.directory == nil {
		return true, nil
	}

	row, e := s.store.User(x, user_query.New().Identifier(identifier))

	if e != nil {
		return false, e
	}

	if row == nil {
		return false, nil
	}

	if row.Source != constant.SourceDirectory {
		return true, nil
	}

	return s.inGroup(x, row.Account)
}
