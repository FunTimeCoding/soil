package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListTags(
	x context.Context,
	_ server.ListTagsRequestObject,
) (server.ListTagsResponseObject, error) {
	tags, e := s.service.Tags(x)

	if unavailable.Is(e) {
		return server.ListTags503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListTags500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListTags200JSONResponse(convert.Tags(tags)), nil
}
