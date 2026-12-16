package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteCable(
	x context.Context,
	r server.DeleteCableRequestObject,
) (server.DeleteCableResponseObject, error) {
	e := s.service.DeleteCable(x, r.Identifier)

	if not_found.Is(e) {
		return server.DeleteCable404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.DeleteCable400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.DeleteCable409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteCable503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteCable500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteCable204Response{}, nil
}
