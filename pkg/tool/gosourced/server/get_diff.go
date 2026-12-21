package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetDiff(
	x context.Context,
	r server.GetDiffRequestObject,
) (server.GetDiffResponseObject, error) {
	result, e := s.diff.DiffSymbols(
		r.Params.Module,
		text(r.Params.Source),
		text(r.Params.Target),
	)

	if not_found.Is(e) {
		return server.GetDiff404JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetDiff500JSONResponse(*s.answer(x, e)), nil
	}

	includeText := r.Params.Text != nil && *r.Params.Text

	return server.GetDiff200JSONResponse(diffResponse(result, includeText)), nil
}
