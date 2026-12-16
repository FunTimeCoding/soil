package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) Reconcile(
	x context.Context,
	r server.ReconcileRequestObject,
) (server.ReconcileResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.Reconcile404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.Reconcile400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.Reconcile500JSONResponse(*s.answer(x, e)), nil
	}

	p, e := s.service.Reconcile(
		x,
		instance,
		r.Params.Full != nil && *r.Params.Full,
		r.Params.Write != nil && *r.Params.Write,
	)

	switch {
	case validation.Is(e):
		return server.Reconcile400JSONResponse(*error_response.New(e)), nil
	case not_found.Is(e):
		return server.Reconcile404JSONResponse(*error_response.New(e)), nil
	case forbidden.Is(e):
		return server.Reconcile403JSONResponse(*error_response.New(e)), nil
	case unavailable.Is(e):
		return server.Reconcile503JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.Reconcile500JSONResponse(*s.answer(x, e)), nil
	}

	return server.Reconcile200JSONResponse(convertPlan(p)), nil
}
