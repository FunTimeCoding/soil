package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListCables(
	x context.Context,
	_ server.ListCablesRequestObject,
) (server.ListCablesResponseObject, error) {
	cables, e := s.service.Cables(x)

	if unavailable.Is(e) {
		return server.ListCables503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListCables500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListCables200JSONResponse(convert.Cables(cables)), nil
}
