package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/panel_query"
)

func (s *Server) GetDashboardQueries(
	x context.Context,
	r server.GetDashboardQueriesRequestObject,
) (server.GetDashboardQueriesResponseObject, error) {
	var q []*panel_query.PanelQuery
	v, e := s.dashboards.Resolve(instanceName(r.Params.Instance))

	if e == nil {
		q, e = v.Queries(x, r.Identifier)
	}

	if e != nil {
		return s.getDashboardQueriesRefused(x, e), nil
	}

	return server.GetDashboardQueries200JSONResponse(
		convert.PanelQueries(q),
	), nil
}
