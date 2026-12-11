package server

import (
	"context"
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

	if e != nil {
		return s.getDashboardExportRefused(x, e), nil
	}

	return server.GetDashboardExport200JSONResponse(convert.Export(d)), nil
}
