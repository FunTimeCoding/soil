package model_context_server

import "github.com/funtimecoding/soil/pkg/web/requester/request"

func (s *Server) Target(path string) *request.Request {
	return request.Absolute(s.Address(path))
}
