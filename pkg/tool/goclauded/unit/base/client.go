package base

import "github.com/funtimecoding/soil/pkg/tool/goclauded/client"

func (s *Server) Client() *client.Client {
	s.t.Helper()
	result := s.NewClient()
	s.t.Cleanup(result.Close)

	return result
}
