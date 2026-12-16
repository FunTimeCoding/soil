package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/convert"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListForwards(
	x context.Context,
	r server.ListForwardsRequestObject,
) (server.ListForwardsResponseObject, error) {
	var phrase string

	if r.Params.Query != nil {
		phrase = *r.Params.Query
	}

	result, e := s.service.Forwards(x, phrase)

	if unavailable.Is(e) {
		return server.ListForwards503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListForwards500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListForwards200JSONResponse(convert.Forwards(result)), nil
}
