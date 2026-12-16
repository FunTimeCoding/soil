package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateVirtualInterface(
	x context.Context,
	r server.CreateVirtualInterfaceRequestObject,
) (server.CreateVirtualInterfaceResponseObject, error) {
	i, e := s.service.CreateVirtualInterface(x, r.Name, r.Body.Name)

	if not_found.Is(e) {
		return server.CreateVirtualInterface404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.CreateVirtualInterface400JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.CreateVirtualInterface503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.CreateVirtualInterface500JSONResponse(
			*s.answer(x, e),
		), nil
	}

	return server.CreateVirtualInterface201JSONResponse(
			*convert.VirtualInterface(i),
		),
		nil
}
