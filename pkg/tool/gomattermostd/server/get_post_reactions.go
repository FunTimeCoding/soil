package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetPostReactions(
	x context.Context,
	r server.GetPostReactionsRequestObject,
) (server.GetPostReactionsResponseObject, error) {
	result, e := s.service.PostReactions(x, r.Identifier)

	if forbidden.Is(e) {
		return server.GetPostReactions403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetPostReactions404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetPostReactions503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetPostReactions500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetPostReactions200JSONResponse(result), nil
}
