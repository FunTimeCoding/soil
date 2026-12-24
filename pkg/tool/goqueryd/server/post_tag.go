package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) PostTag(
	x context.Context,
	r server.PostTagRequestObject,
) (server.PostTagResponseObject, error) {
	collection := ""

	if r.Body.Collection != nil {
		collection = *r.Body.Collection
	}

	if e := s.service.SetSourceType(
		x,
		collection,
		r.Body.Path,
		r.Body.SourceType,
	); e != nil {
		return server.PostTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostTag200Response{}, nil
}
