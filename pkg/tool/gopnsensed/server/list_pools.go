package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListPools(
	x context.Context,
	r server.ListPoolsRequestObject,
) (server.ListPoolsResponseObject, error) {
	var phrase string

	if r.Params.Query != nil {
		phrase = *r.Params.Query
	}

	result, e := s.service.Pools(x, phrase)

	if unavailable.Is(e) {
		return server.ListPools503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListPools500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListPools200JSONResponse(convert.Pools(result)), nil
}
