package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CreatePlatform(
	x context.Context,
	r server.CreatePlatformRequestObject,
) (server.CreatePlatformResponseObject, error) {
	result, e := s.service.CreatePlatform(x, r.Body.Name)

	if validation.Is(e) {
		return server.CreatePlatform400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CreatePlatform503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CreatePlatform500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CreatePlatform201JSONResponse(*convert.Platform(result)), nil
}
