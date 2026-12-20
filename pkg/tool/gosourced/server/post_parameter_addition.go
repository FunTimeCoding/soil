package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/concern_text"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostParameterAddition(
	x context.Context,
	r server.PostParameterAdditionRequestObject,
) (server.PostParameterAdditionResponseObject, error) {
	m, okay := s.module.Module(r.Body.Module)

	if !okay {
		return server.PostParameterAddition404JSONResponse(
			*error_response.New(
				not_found.New(constant.ModuleKind, r.Body.Module),
			),
		), nil
	}

	additions, e := additionParameters(r.Body.Functions)

	if e != nil {
		return server.PostParameterAddition400JSONResponse(
			*error_response.New(e),
		), nil
	}

	result, e := s.symbol.AddParameters(
		x,
		m.Directory,
		additions,
		values(r.Body.Imports),
		r.Body.DryRun != nil && *r.Body.DryRun,
	)

	if e != nil {
		return server.PostParameterAddition500JSONResponse(*s.answer(x, e)), nil
	}

	if refused := concern_text.Unfixed(result.Entries); len(refused) > 0 {
		return server.PostParameterAddition400JSONResponse(
			*error_response.New(
				validation.New("%s", concern_text.Join(refused)),
			),
		), nil
	}

	return server.PostParameterAddition200JSONResponse(
		server.AdditionResponse{Concerns: checkConcerns(result.Entries)},
	), nil
}
