package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
)

func (s *Server) DescribeTable(
	x context.Context,
	r server.DescribeTableRequestObject,
) (server.DescribeTableResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.DescribeTable404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.DescribeTable400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.DescribeTable500JSONResponse(
			*s.answerMessage(x, e, ""),
		), nil
	}

	rows, e := s.catalog.DescribeTable(x, instance, r.Table)

	if conflict.Is(e) {
		return server.DescribeTable409JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.DescribeTable500JSONResponse(
			*s.answerMessage(x, e, ""),
		), nil
	}

	return server.DescribeTable200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
