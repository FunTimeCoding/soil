package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/generated/server"
)

func (s *Server) RequestPower(
	x context.Context,
	r server.RequestPowerRequestObject,
) (server.RequestPowerResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Body.Instance)

	if not_found.Is(e) {
		return server.RequestPower404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.RequestPower400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.RequestPower500JSONResponse(*s.answer(x, e)), nil
	}

	change, f := s.service.Power(
		x,
		instance,
		string(r.Body.Operation),
		r.Body.Force != nil && *r.Body.Force,
	)

	if validation.Is(f) {
		return server.RequestPower400JSONResponse(*clientError(f)), nil
	}

	if forbidden.Is(f) {
		return server.RequestPower403JSONResponse(*clientError(f)), nil
	}

	if conflict.Is(f) {
		return server.RequestPower409JSONResponse(*clientError(f)), nil
	}

	if unavailable.Is(f) {
		return server.RequestPower503JSONResponse(*clientError(f)), nil
	}

	if f != nil {
		return server.RequestPower500JSONResponse(*s.answer(x, f)), nil
	}

	result := server.RequestPower200JSONResponse{
		Instance:  instance,
		Power:     change.Power,
		Requested: change.Requested,
	}

	if change.Recorded != "" {
		result.RecordedStatus = &change.Recorded
	}

	if change.RecordFailure != "" {
		result.RecordFailure = &change.RecordFailure
	}

	return result, nil
}
