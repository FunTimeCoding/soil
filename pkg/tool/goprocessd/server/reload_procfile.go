package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ReloadProcfile(
	x context.Context,
	_ server.ReloadProcfileRequestObject,
) (server.ReloadProcfileResponseObject, error) {
	e := s.service.ReloadProcfile()

	if validation.Is(e) {
		return server.ReloadProcfile400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ReloadProcfile500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ReloadProcfile204Response{}, nil
}
