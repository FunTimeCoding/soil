package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
)

func (s *Store) AuthenticationSessions(x context.Context) (
	[]*authentication_session.AuthenticationSession,
	error,
) {
	var result []*authentication_session.AuthenticationSession
	e := s.database(x).Order("last_use_time desc").Find(&result).Error

	return result, e
}
