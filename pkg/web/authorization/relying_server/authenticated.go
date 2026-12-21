package relying_server

import "github.com/funtimecoding/soil/pkg/web/authorization/signed_user"

func (s *Server) Authenticated() []*signed_user.User {
	s.lock.Lock()
	defer s.lock.Unlock()

	return append([]*signed_user.User{}, s.authenticated...)
}
