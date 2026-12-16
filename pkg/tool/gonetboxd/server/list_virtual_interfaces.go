package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListVirtualInterfaces(
	x context.Context,
	r server.ListVirtualInterfacesRequestObject,
) (server.ListVirtualInterfacesResponseObject, error) {
	interfaces, e := s.service.VirtualInterfaces(x, r.Name)

	if ambiguous.Is(e) {
		return server.ListVirtualInterfaces400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.ListVirtualInterfaces404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.ListVirtualInterfaces503JSONResponse(
			*error_response.New(e),
		), nil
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
