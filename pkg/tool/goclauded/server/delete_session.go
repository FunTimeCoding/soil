package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) DeleteSession(
	x context.Context,
	r server.DeleteSessionRequestObject,
) (server.DeleteSessionResponseObject, error) {
	confirm := ""

	if r.Params.Confirm != nil {
		confirm = *r.Params.Confirm
	}

	result, e := s.session.DeleteSession(x, r.Identifier, confirm)

	if e != nil {
		if refusal.Is(e) {
			return server.DeleteSession409JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.DeleteSession500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteSession200JSONResponse(*deletionResponse(result)), nil
}
