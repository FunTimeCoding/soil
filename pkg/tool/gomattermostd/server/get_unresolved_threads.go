package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetUnresolvedThreads(
	x context.Context,
	r server.GetUnresolvedThreadsRequestObject,
) (server.GetUnresolvedThreadsResponseObject, error) {
	threads, e := s.service.UnresolvedThreads(x, r.Name, r.Params.Since)

	if forbidden.Is(e) {
		return server.GetUnresolvedThreads403JSONResponse(
			*error_response.New(e),
		), nil
	}

	if not_found.Is(e) {
		return server.GetUnresolvedThreads404JSONResponse(
			*error_response.New(e),
		), nil
	}

	if unavailable.Is(e) {
		return server.GetUnresolvedThreads503JSONResponse(
			*error_response.New(e),
		), nil
	}

	if e != nil {
		return server.GetUnresolvedThreads500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetUnresolvedThreads200JSONResponse(
		convertThreads(threads),
	), nil
}
