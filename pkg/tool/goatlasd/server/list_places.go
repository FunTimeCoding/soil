package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListPlaces(
	x context.Context,
	_ server.ListPlacesRequestObject,
) (server.ListPlacesResponseObject, error) {
	v, e := s.service.Places()

	if e != nil {
		return server.ListPlaces500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPlaces200JSONResponse(convert.PlaceSlice(v)), nil
}
