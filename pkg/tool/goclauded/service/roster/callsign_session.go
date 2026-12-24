package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) CallsignSession(x context.Context, c string) (*session.Session, error) {
	return s.store.CallsignSession(x, c)
}
