package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) DeleteContext(
	x context.Context,
	r server.DeleteContextRequestObject,
) (server.DeleteContextResponseObject, error) {
	deleted, e := s.service.RemoveContext(
		x,
		r.Params.Collection,
		r.Params.PathPrefix,
	)

	if e != nil {
		return server.DeleteContext500JSONResponse(*s.answer(x, e)), nil
	}

	return server.DeleteContext200JSONResponse{Deleted: new(deleted)}, nil
}
