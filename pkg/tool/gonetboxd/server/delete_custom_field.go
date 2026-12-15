package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
)

func (s *Server) DeleteCustomField(
	x context.Context,
	r server.DeleteCustomFieldRequestObject,
) (server.DeleteCustomFieldResponseObject, error) {
	e := s.service.DeleteCustomField(x, r.Name)

	if not_found.Is(e) {
		return server.DeleteCustomField404JSONResponse(*clientError(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.DeleteCustomField400JSONResponse(*clientError(e)), nil
	}

	if conflict.Is(e) {
		return server.DeleteCustomField409JSONResponse(*clientError(e)), nil
	}

	if unavailable.Is(e) {
		return server.DeleteCustomField503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.DeleteCustomField500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteCustomField204Response{}, nil
}
