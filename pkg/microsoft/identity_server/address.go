package identity_server

import "github.com/funtimecoding/soil/pkg/strings/join"

func (s *Server) address(path string) string {
	return join.Empty(s.server.URL, route(path))
}
