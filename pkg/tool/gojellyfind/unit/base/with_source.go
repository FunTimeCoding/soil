package base

import "github.com/funtimecoding/soil/pkg/jellyfin/mock_client"

func WithSource(c *mock_client.Client) Option {
	return func(s *Server) {
		s.Source = c
	}
}
