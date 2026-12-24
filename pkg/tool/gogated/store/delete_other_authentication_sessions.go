package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
)

func (s *Store) DeleteOtherAuthenticationSessions(x context.Context, identifier string) error {
	return s.database(x).Where("identifier <> ?", identifier).
		Delete(authentication_session.Stub()).Error
}
