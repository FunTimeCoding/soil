package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/exported"
)

func (s *Server) GetDashboardExport(
	x context.Context,
	r server.GetDashboardExportRequestObject,
) (server.GetDashboardExportResponseObject, error) {
	var d *exported.Exported
	v, e := s.dashboards.Resolve(instanceName(r.Params.Instance))

	if e == nil {
		d, e = v.Export(x, r.Identifier)
	}

	if not_selected.Is(e) {
		return server.GetDashboardExport400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.GetDashboardExport404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboardExport503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboardExport500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboardExport200JSONResponse(convert.Export(d)), nil
}
