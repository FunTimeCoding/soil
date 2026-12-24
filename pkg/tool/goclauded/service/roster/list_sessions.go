package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) ListSessions(x context.Context) ([]session.Session, error) {
	return s.store.ListSessions(x)
}
