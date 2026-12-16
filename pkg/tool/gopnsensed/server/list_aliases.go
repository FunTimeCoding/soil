package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListAliases(
	x context.Context,
	r server.ListAliasesRequestObject,
) (server.ListAliasesResponseObject, error) {
	var phrase string

	if r.Params.Query != nil {
		phrase = *r.Params.Query
	}

	result, e := s.service.Aliases(x, phrase)

	if unavailable.Is(e) {
		return server.ListAliases503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListAliases500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListAliases200JSONResponse(convert.Aliases(result)), nil
}
