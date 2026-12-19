package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"time"
)

func (s *Store) CleanExpiredAuthenticationSessions() error {
	now := time.Now()

	return s.mapper.Where(
		"last_use_time < ? OR create_time < ?",
		now.Add(-constant.AuthenticationIdleTimeToLive),
		now.Add(-constant.AuthenticationAbsoluteTimeToLive),
	).Delete(authentication_session.Stub()).Error
}
