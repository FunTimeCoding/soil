package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListInterfaces(
	x context.Context,
	_ server.ListInterfacesRequestObject,
) (server.ListInterfacesResponseObject, error) {
	result, e := s.service.Interfaces(x)

	if unavailable.Is(e) {
		return server.ListInterfaces503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListInterfaces500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListInterfaces200JSONResponse(
		convert.NetworkInterfaces(result),
	), nil
}
