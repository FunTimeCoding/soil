package server

import (
	"context"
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

	if e != nil {
		return s.getDashboardsRefused(x, e), nil
	}

	return server.GetDashboards200JSONResponse(convert.Listings(l)), nil
}
