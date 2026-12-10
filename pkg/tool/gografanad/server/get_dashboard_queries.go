package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
)

func (s *Server) GetDashboardQueries(
	x context.Context,
	r server.GetDashboardQueriesRequestObject,
) (server.GetDashboardQueriesResponseObject, error) {
	q, e := s.service.Queries(x, r.Identifier)

	if not_found.Is(e) {
		return server.GetDashboardQueries404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboardQueries503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboardQueries500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboardQueries200JSONResponse(convert.PanelQueries(q)), nil
}
