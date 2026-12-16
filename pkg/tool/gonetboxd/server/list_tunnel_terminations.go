package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListTunnelTerminations(
	x context.Context,
	_ server.ListTunnelTerminationsRequestObject,
) (server.ListTunnelTerminationsResponseObject, error) {
	terminations, e := s.service.TunnelTerminations(x)

	if unavailable.Is(e) {
		return server.ListTunnelTerminations503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.ListTunnelTerminations500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.ListTunnelTerminations200JSONResponse(
			convert.TunnelTerminations(terminations),
		),
		nil
}
