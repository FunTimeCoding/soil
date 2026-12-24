package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) FindSession(
	x context.Context,
	identifier string,
) (*session.Session, bool, error) {
	return s.store.FindSession(x, identifier)
}
