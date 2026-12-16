package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreateLocation(
	x context.Context,
	r server.CreateLocationRequestObject,
) (server.CreateLocationResponseObject, error) {
	result, e := s.service.CreateLocation(x, r.Body.Name, r.Body.Site)

	if validation.Is(e) {
		return server.CreateLocation400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreateLocation503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreateLocation500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreateLocation201JSONResponse(*convert.Location(result)), nil
}
