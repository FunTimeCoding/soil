package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
)

func (s *Server) ListDependencies(
	x context.Context,
	r server.ListDependenciesRequestObject,
) (server.ListDependenciesResponseObject, error) {
	f := dependency_filter.New()

	if r.Params.Host != nil {
		f.Host(*r.Params.Host)
	}

	v, e := s.service.Dependencies(x, f)

	if e != nil {
		return server.ListDependencies500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListDependencies200JSONResponse(convert.DependencySlice(v)), nil
}
