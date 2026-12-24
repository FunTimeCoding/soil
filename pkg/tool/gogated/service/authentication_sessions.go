package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
)

func (s *Service) AuthenticationSessions(x context.Context) (
	[]*authentication_session.AuthenticationSession,
	error,
) {
	return s.store.AuthenticationSessions(x)
}
