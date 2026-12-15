package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func (s *Server) ListVirtualInterfaces(
	x context.Context,
	r server.ListVirtualInterfacesRequestObject,
) (server.ListVirtualInterfacesResponseObject, error) {
	interfaces, e := s.service.VirtualInterfaces(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListVirtualInterfaces400JSONResponse(*clientError(e)), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualInterfaces404JSONResponse(*clientError(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualInterfaces503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.ListVirtualInterfaces500JSONResponse(*s.answer(x, e)),
			nil
	}

	return server.ListVirtualInterfaces200JSONResponse(
			convert.Interfaces(interfaces),
		),
		nil
}
