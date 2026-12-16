package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListLocations(
	x context.Context,
	_ server.ListLocationsRequestObject,
) (server.ListLocationsResponseObject, error) {
	locations, e := s.service.Locations(x)

	if unavailable.Is(e) {
		return server.ListLocations503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListLocations500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListLocations200JSONResponse(convert.Locations(locations)), nil
}
