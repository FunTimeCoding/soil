package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/listing"
)

func (s *Server) GetDashboards(
	x context.Context,
	r server.GetDashboardsRequestObject,
) (server.GetDashboardsResponseObject, error) {
	var l []*listing.Listing
	v, e := s.dashboards.Resolve(instanceName(r.Params.Instance))

	if e == nil {
		l, e = v.Dashboards(x)
	}

	if not_selected.Is(e) {
		return server.GetDashboards400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.GetDashboards404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboards503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboards500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboards200JSONResponse(convert.Listings(l)), nil
}
