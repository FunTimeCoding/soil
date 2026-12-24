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

func (s *Server) GetStatus(
	x context.Context,
	r server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.GetStatus404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.GetStatus400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	v, f := s.service.Status(x, instance)

	if validation.Is(f) {
		return server.GetStatus400JSONResponse(*error_response.New(f)), nil
	}

	if forbidden.Is(f) {
		return server.GetStatus403JSONResponse(*error_response.New(f)), nil
	}

	if unavailable.Is(f) {
		return server.GetStatus503JSONResponse(*error_response.New(f)), nil
	}

	if f != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, f)), nil
	}

	return server.GetStatus200JSONResponse{
		Instance:      v.Instance,
		Host:          v.Host,
		Provisioning:  v.Provisioning,
		ScreenEnabled: v.ScreenEnabled,
		ScreenTimeout: v.ScreenTimeout,
		Listener:      v.Listener,
		Redirection:   v.Redirection,
		ScreenService: v.ScreenService,
		Consent:       v.Consent,
		Power:         v.Power,
		Available:     v.Available,
		Operations:    operationResponses(v.Operations),
	}, nil
}
