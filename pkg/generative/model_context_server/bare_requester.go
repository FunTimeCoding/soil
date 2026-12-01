package model_context_server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"net/http"
)

func (s *Server) bareRequester(c *http.Client) *requester.Requester {
	return requester.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Port),
	).WithClient(c)
}
