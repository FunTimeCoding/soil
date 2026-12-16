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

func (s *Server) ListTables(
	x context.Context,
	r server.ListTablesRequestObject,
) (server.ListTablesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListTables404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListTables400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListTables500JSONResponse(*s.answer(x, e)), nil
	}

	var schema string

	if r.Params.Schema != nil {
		schema = *r.Params.Schema
	}

	rows, e := s.catalog.ListTables(x, instance, schema)

	if validation.Is(e) {
		return server.ListTables400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.ListTables403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.ListTables409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.ListTables503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListTables500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListTables200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
