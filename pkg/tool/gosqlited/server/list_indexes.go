package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListIndexes(
	x context.Context,
	r server.ListIndexesRequestObject,
) (server.ListIndexesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.ListIndexes404JSONResponse(*error_response.New(e)), nil
	}

	if not_selected.Is(e) {
		return server.ListIndexes400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListIndexes500JSONResponse(*s.answer(x, e)), nil
	}

	rows, e := s.catalog.ListIndexes(x, instance, r.Params.Table)

	if conflict.Is(e) {
		return server.ListIndexes409JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListIndexes500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListIndexes200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
