package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) AllSessions(
	x context.Context,
	limit int,
	offset int,
) ([]session.Session, error) {
	return s.store.AllSessions(x, limit, offset)
}
