package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteAddress(
	x context.Context,
	r server.DeleteAddressRequestObject,
) (server.DeleteAddressResponseObject, error) {
	e := s.service.DeleteInternet(x, r.Identifier)

	if validation.Is(e) {
		return server.DeleteAddress400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.DeleteAddress409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteAddress503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteAddress500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteAddress204Response{}, nil
}
