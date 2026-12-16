package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) CloseView(
	x context.Context,
	r server.CloseViewRequestObject,
) (server.CloseViewResponseObject, error) {
	e := s.service.CloseView(x, r.Id)

	if not_found.Is(e) {
		return server.CloseView404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.CloseView503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.CloseView500JSONResponse(*s.answer(x, e)), nil
	}

	return server.CloseView204Response{}, nil
}
