package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetStats(
	x context.Context,
	_ server.GetStatsRequestObject,
) (server.GetStatsResponseObject, error) {
	result, e := s.service.UserStats(x)

	if forbidden.Is(e) {
		return server.GetStats403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetStats503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetStats500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetStats200JSONResponse(*convert.Stats(result)), nil
}
