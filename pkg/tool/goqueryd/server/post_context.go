package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) PostContext(
	x context.Context,
	r server.PostContextRequestObject,
) (server.PostContextResponseObject, error) {
	if e := s.service.AddContext(
		x,
		r.Body.Collection,
		r.Body.PathPrefix,
		r.Body.Description,
	); e != nil {
		return server.PostContext500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostContext200Response{}, nil
}
