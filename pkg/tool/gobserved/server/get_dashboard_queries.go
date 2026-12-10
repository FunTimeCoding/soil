package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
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

	if not_selected.Is(e) {
		return server.GetDashboardQueries400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.GetDashboardQueries404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboardQueries503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboardQueries500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboardQueries200JSONResponse(
		convert.PanelQueries(q),
	), nil
}
