package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetChoiceSet(
	x context.Context,
	r server.GetChoiceSetRequestObject,
) (server.GetChoiceSetResponseObject, error) {
	result, e := s.service.ChoiceSet(x, r.Name)

	if not_found.Is(e) {
		return server.GetChoiceSet404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetChoiceSet503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetChoiceSet500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetChoiceSet200JSONResponse(*convert.ChoiceSet(result)), nil
}
