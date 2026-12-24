package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
)

func (s *Service) AuthenticateUser(
	x context.Context,
	mail string,
	password string,
	source string,
) (*user.User, error) {
	if s.directory == nil || source != constant.SourceDirectory {
		return s.store.AuthenticateUser(x, mail, password)
	}

	return s.authenticateDirectory(x, mail, password)
}
