package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Service) GetLoginSession(
	x context.Context,
	identifier string,
) (*login_session.LoginSession, error) {
	return s.store.GetLoginSession(x, identifier)
}
