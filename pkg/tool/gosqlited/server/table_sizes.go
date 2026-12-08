package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/server"
)

func (s *Server) TableSizes(
	x context.Context,
	r server.TableSizesRequestObject,
) (server.TableSizesResponseObject, error) {
	instance, e := s.inventory.ResolveParameter(r.Params.Instance)

	if not_found.Is(e) {
		return server.TableSizes404JSONResponse(*clientError(e)), nil
	}

	if not_selected.Is(e) {
		return server.TableSizes400JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.TableSizes500JSONResponse(*s.answerMessage(x, e, "")), nil
	}

	rows, e := s.catalog.TableSizes(x, instance)

	if conflict.Is(e) {
		return server.TableSizes409JSONResponse(*clientError(e)), nil
	}

	if e != nil {
		return server.TableSizes500JSONResponse(*s.answerMessage(x, e, "")), nil
	}

	return server.TableSizes200JSONResponse{
		Columns: rows.Columns,
		Rows:    rows.Rows,
	}, nil
}
