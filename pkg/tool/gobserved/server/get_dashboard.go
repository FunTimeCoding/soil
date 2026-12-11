package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pair"
)

func (s *Server) GetDashboard(
	x context.Context,
	r server.GetDashboardRequestObject,
) (server.GetDashboardResponseObject, error) {
	var p *pair.Pair
	v, e := s.dashboards.Resolve(instanceName(r.Params.Instance))

	if e == nil {
		p, e = v.Dashboard(x, r.Identifier)
	}

	if e != nil {
		return s.getDashboardRefused(x, e), nil
	}

	return server.GetDashboard200JSONResponse(convert.Detail(p)), nil
}
