package cookie_server

import "github.com/funtimecoding/soil/pkg/strings/join"

func (s *Server) Locator(path string) string {
	return join.Empty(s.server.URL, path)
}
