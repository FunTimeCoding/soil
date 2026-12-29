package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetCallers(
	x context.Context,
	r server.GetCallersRequestObject,
) (server.GetCallersResponseObject, error) {
	module := ""

	if r.Params.Module != nil {
		module = *r.Params.Module
	}

	c, e := s.reference.Callers(module, r.Params.Package, r.Params.Type)

	switch {
	case not_found.Is(e):
		return server.GetCallers404JSONResponse(*error_response.New(e)), nil
	case validation.Is(e):
		return server.GetCallers400JSONResponse(*error_response.New(e)), nil
	case e != nil:
		return server.GetCallers500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetCallers200JSONResponse(callersResponse(c)), nil
}
