package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
	"time"
)

func (s *Store) CleanExpiredLoginSessions(x context.Context) error {
	cutoff := time.Now().Add(-constant.LoginSessionLifetime)

	return s.database(x).Where("create_time < ?", cutoff).
		Delete(login_session.Stub()).Error
}
