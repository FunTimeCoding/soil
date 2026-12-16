package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateTunnelGroup(
	x context.Context,
	r server.CreateTunnelGroupRequestObject,
) (server.CreateTunnelGroupResponseObject, error) {
	g, e := s.service.CreateTunnelGroup(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreateTunnelGroup400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateTunnelGroup503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateTunnelGroup500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateTunnelGroup201JSONResponse(*convert.TunnelGroup(g)), nil
}
