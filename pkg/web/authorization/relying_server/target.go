package relying_server

import "github.com/funtimecoding/soil/pkg/web/requester/request"

func (s *Server) Target(path string) *request.Request {
	return s.served.Target(path).StopAtRedirect()
}
