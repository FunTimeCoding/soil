package model_context_server

import (
	"github.com/funtimecoding/soil/pkg/web/requester"
	"net/http"
)

func (s *Server) bareRequester(c *http.Client) *requester.Requester {
	return requester.New(s.origin(s.Port)).WithClient(c)
}
