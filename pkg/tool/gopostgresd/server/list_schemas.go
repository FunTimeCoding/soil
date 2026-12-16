package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListSchemas(
	x context.Context,
	r server.ListSchemasRequestObject,
) (server.ListSchemasResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListSchemas404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListSchemas400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListSchemas500JSONResponse(*s.answer(x, e)), nil
	}

	rows, e := s.catalog.ListSchemas(x, instance)

	if validation.Is(e) {
		return server.ListSchemas400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.ListSchemas403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.ListSchemas409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListSchemas503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListSchemas500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListSchemas200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
