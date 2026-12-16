package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EnableRedirection(
	x context.Context,
	r server.EnableRedirectionRequestObject,
) (server.EnableRedirectionResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Body.Instance)

	if not_found.Is(e) {
		return server.EnableRedirection404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.EnableRedirection400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EnableRedirection500JSONResponse(*s.answer(x, e)), nil
	}

	enabled, f := s.service.EnableRedirection(x, instance)

	if validation.Is(f) {
		return server.EnableRedirection400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.EnableRedirection403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.EnableRedirection503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.EnableRedirection500JSONResponse(*s.answer(x, f)), nil
	}

	if enabled == nil {
		enabled = []string{}
	}

	return server.EnableRedirection200JSONResponse{
		Instance: instance,
		Enabled:  enabled,
	}, nil
}
