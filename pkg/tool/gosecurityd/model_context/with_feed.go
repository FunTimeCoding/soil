package model_context

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/feed"

func (s *Server) WithFeed(f *feed.Service) *Server {
	s.feed = f

	return s
}
