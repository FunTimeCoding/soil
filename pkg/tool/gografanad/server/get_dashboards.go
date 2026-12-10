package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
)

func (s *Server) GetDashboards(
	x context.Context,
	_ server.GetDashboardsRequestObject,
) (server.GetDashboardsResponseObject, error) {
	l, e := s.service.Dashboards(x)

	if unavailable.Is(e) {
		return server.GetDashboards503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboards500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboards200JSONResponse(convert.Listings(l)), nil
}
