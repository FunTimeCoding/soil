package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteService(
	x context.Context,
	r server.DeleteServiceRequestObject,
) (server.DeleteServiceResponseObject, error) {
	e := s.service.DeleteService(x, r.Identifier)

	if not_found.Is(e) {
		return server.DeleteService404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.DeleteService400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteService503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DeleteService500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteService204Response{}, nil
}
