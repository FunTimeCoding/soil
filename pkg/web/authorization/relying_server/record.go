package relying_server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
)

func (s *Server) record(_ context.Context, u *signed_user.User) error {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.failure != nil {
		return s.failure
	}

	s.authenticated = append(s.authenticated, u)

	return nil
}
