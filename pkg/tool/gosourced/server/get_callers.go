package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetCallers(
	x context.Context,
	r server.GetCallersRequestObject,
) (server.GetCallersResponseObject, error) {
	m, okay := s.module.Module(r.Params.Module)

	if !okay {
		return server.GetCallers404JSONResponse(
			*error_response.New(
				not_found.New(constant.ModuleKind, r.Params.Module),
			),
		), nil
	}

	c, e := s.reference.Callers(m.Directory, r.Params.Package, r.Params.Type)

	if validation.Is(e) {
		return server.GetCallers400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetCallers500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetCallers200JSONResponse(callersResponse(c)), nil
}
