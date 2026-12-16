package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetChannelPosts(
	x context.Context,
	r server.GetChannelPostsRequestObject,
) (server.GetChannelPostsResponseObject, error) {
	posts, e := s.service.ChannelPosts(x, r.Name, r.Params.Since)

	if forbidden.Is(e) {
		return server.GetChannelPosts403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetChannelPosts404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetChannelPosts503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetChannelPosts500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetChannelPosts200JSONResponse(convertPosts(posts)), nil
}
