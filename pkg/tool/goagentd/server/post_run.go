package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostRun(
	x context.Context,
	r server.PostRunRequestObject,
) (server.PostRunResponseObject, error) {
	e := s.service.Run(r.Body.Intent)

	if e == nil {
		return server.PostRun202Response{}, nil
	}

	if validation.Is(e) {
		return server.PostRun400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.PostRun409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.PostRun503JSONResponse(*error_response.New(e)), nil
	}

	return server.PostRun500JSONResponse(*s.answer(x, e)), nil
}
