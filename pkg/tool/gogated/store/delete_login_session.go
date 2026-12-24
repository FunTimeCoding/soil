package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
)

func (s *Store) DeleteLoginSession(x context.Context, identifier string) error {
	return s.database(x).Where("identifier = ?", identifier).
		Delete(login_session.Stub()).Error
}
