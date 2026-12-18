package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
)

func (s *Server) ListWorkloads(
	x context.Context,
	r server.ListWorkloadsRequestObject,
) (server.ListWorkloadsResponseObject, error) {
	var place string
	var source string
	var packageName string

	if r.Params.Host != nil {
		place = *r.Params.Host
	}

	if r.Params.Source != nil {
		source = *r.Params.Source
	}

	if r.Params.Package != nil {
		packageName = *r.Params.Package
	}

	v, e := s.service.MatchingWorkloads(place, source, packageName)

	if e != nil {
		return server.ListWorkloads500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListWorkloads200JSONResponse(convert.WorkloadSlice(v)), nil
}
