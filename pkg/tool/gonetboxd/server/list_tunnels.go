package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListTunnels(
	x context.Context,
	_ server.ListTunnelsRequestObject,
) (server.ListTunnelsResponseObject, error) {
	tunnels, e := s.service.Tunnels(x)

	if unavailable.Is(e) {
		return server.ListTunnels503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListTunnels500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListTunnels200JSONResponse(convert.Tunnels(tunnels)), nil
}
