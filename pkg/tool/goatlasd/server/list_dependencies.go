package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListDependencies(
	x context.Context,
	r server.ListDependenciesRequestObject,
) (server.ListDependenciesResponseObject, error) {
	var place string

	if r.Params.Place != nil {
		place = *r.Params.Place
	}

	v, e := s.service.DependenciesAt(place)

	if e != nil {
		return server.ListDependencies500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListDependencies200JSONResponse(convert.DependencySlice(v)), nil
}
