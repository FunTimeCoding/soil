package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/types/edit"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) EditView(
	x context.Context,
	r server.EditViewRequestObject,
) (server.EditViewResponseObject, error) {
	v, e := s.service.EditView(
		x,
		edit.New(
			r.Id,
			r.Body.OldString,
			r.Body.NewString,
			r.Body.ReplaceAll != nil && *r.Body.ReplaceAll,
		),
	)

	if validation.Is(e) {
		return server.EditView400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.EditView404JSONResponse(*error_response.New(e)), nil
	}

	if conflict.Is(e) {
		return server.EditView409JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.EditView503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.EditView500JSONResponse(*s.answer(x, e)), nil
	}

	return server.EditView200JSONResponse(*convertView(v)), nil
}
