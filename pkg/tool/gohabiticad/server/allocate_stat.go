package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) AllocateStat(
	x context.Context,
	r server.AllocateStatRequestObject,
) (server.AllocateStatResponseObject, error) {
	result, e := s.service.Allocate(x, string(r.Stat))

	if validation.Is(e) {
		return server.AllocateStat400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.AllocateStat403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.AllocateStat503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.AllocateStat500JSONResponse(*s.answer(x, e)), nil
	}

	return server.AllocateStat200JSONResponse(*convert.Stats(result)), nil
}
