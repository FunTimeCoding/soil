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

func (s *Server) RemoveVirtualLabel(
	x context.Context,
	r server.RemoveVirtualLabelRequestObject,
) (server.RemoveVirtualLabelResponseObject, error) {
	e := s.service.RemoveVirtualLabel(x, r.Name, r.Key)

	if not_found.Is(e) {
		return server.RemoveVirtualLabel404JSONResponse(*error_response.New(e)), nil
	}

	if validation.Is(e) || ambiguous.Is(e) {
		return server.RemoveVirtualLabel400JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.RemoveVirtualLabel409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.RemoveVirtualLabel503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.RemoveVirtualLabel500JSONResponse(*s.answer(x, e)), nil
	}

	return server.RemoveVirtualLabel204Response{}, nil
}
