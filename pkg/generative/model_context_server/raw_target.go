package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
)

func (s *Server) RawTarget(path string) *request.Request {
	return request.Absolute(join.Empty(s.Address(""), path))
}
