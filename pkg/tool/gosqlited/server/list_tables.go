package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
)

func (s *Server) ListTables(
	x context.Context,
	r server.ListTablesRequestObject,
) (server.ListTablesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListTables404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListTables400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.ListTables500JSONResponse(*s.answerMessage(x, e, "")), nil
	}

	rows, e := s.catalog.ListTables(x, instance)

	if conflict.Is(e) {
		return server.ListTables409JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.ListTables500JSONResponse(*s.answerMessage(x, e, "")), nil
	}

	return server.ListTables200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
