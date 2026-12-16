package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListPlatforms(
	x context.Context,
	_ server.ListPlatformsRequestObject,
) (server.ListPlatformsResponseObject, error) {
	platforms, e := s.service.Platforms(x)

	if unavailable.Is(e) {
		return server.ListPlatforms503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListPlatforms500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPlatforms200JSONResponse(convert.Platforms(platforms)), nil
}
