package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListManufacturers(
	x context.Context,
	_ server.ListManufacturersRequestObject,
) (server.ListManufacturersResponseObject, error) {
	manufacturers, e := s.service.Manufacturers(x)

	if unavailable.Is(e) {
		return server.ListManufacturers503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListManufacturers500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListManufacturers200JSONResponse(
		convert.Manufacturers(manufacturers),
	), nil
}
