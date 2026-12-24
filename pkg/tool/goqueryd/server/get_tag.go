package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) GetTag(
	x context.Context,
	r server.GetTagRequestObject,
) (server.GetTagResponseObject, error) {
	collection := ""

	if r.Params.Collection != nil {
		collection = *r.Params.Collection
	}

	sourceType, e := s.service.GetSourceType(x, collection, r.Params.Path)

	if e != nil {
		return server.GetTag500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetTag200JSONResponse{SourceType: new(sourceType)}, nil
}
