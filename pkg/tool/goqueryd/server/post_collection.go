package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) PostCollection(
	x context.Context,
	r server.PostCollectionRequestObject,
) (server.PostCollectionResponseObject, error) {
	pattern := ""

	if r.Body.Pattern != nil {
		pattern = *r.Body.Pattern
	}

	if e := s.service.AddCollection(x, r.Body.Name, r.Body.Path, pattern); e != nil {
		return server.PostCollection500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostCollection200Response{}, nil
}
