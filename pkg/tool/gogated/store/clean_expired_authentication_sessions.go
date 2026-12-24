package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"time"
)

func (s *Store) CleanExpiredAuthenticationSessions(x context.Context) error {
	now := time.Now()

	return s.database(x).Where(
		"last_use_time < ? OR create_time < ?",
		now.Add(-constant.AuthenticationIdleLifetime),
		now.Add(-constant.AuthenticationAbsoluteLifetime),
	).Delete(authentication_session.Stub()).Error
}
