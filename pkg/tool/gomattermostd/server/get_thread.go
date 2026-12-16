package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetThread(
	x context.Context,
	r server.GetThreadRequestObject,
) (server.GetThreadResponseObject, error) {
	replies, e := s.service.PostThread(x, r.Identifier)

	if forbidden.Is(e) {
		return server.GetThread403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetThread404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetThread503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetThread500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetThread200JSONResponse(convertPosts(replies)), nil
}
