package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Server) ListWorkloads(
	x context.Context,
	r server.ListWorkloadsRequestObject,
) (server.ListWorkloadsResponseObject, error) {
	f := workload_filter.New()

	if r.Params.Host != nil {
		f.Host(*r.Params.Host)
	}

	if r.Params.Source != nil {
		f.Source(*r.Params.Source)
	}

	if r.Params.Package != nil {
		f.Package(*r.Params.Package)
	}

	v, e := s.service.Workloads(x, f)

	if e != nil {
		return server.ListWorkloads500JSONResponse(*s.answer(x, e)), nil
	}

	return server.ListWorkloads200JSONResponse(convert.WorkloadSlice(v)), nil
}
