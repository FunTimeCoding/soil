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

func (s *Server) DescribeTable(
	x context.Context,
	r server.DescribeTableRequestObject,
) (server.DescribeTableResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.DescribeTable404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.DescribeTable400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DescribeTable500JSONResponse(*s.answer(x, e)), nil
	}

	var schema string

	if r.Params.Schema != nil {
		schema = *r.Params.Schema
	}

	rows, e := s.catalog.DescribeTable(x, instance, schema, r.Table)

	if validation.Is(e) {
		return server.DescribeTable400JSONResponse(*error_response.New(e)), nil
	}

	if forbidden.Is(e) {
		return server.DescribeTable403JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.DescribeTable409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.DescribeTable503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.DescribeTable500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DescribeTable200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
