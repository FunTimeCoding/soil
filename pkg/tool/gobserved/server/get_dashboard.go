package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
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

	if not_selected.Is(e) {
		return server.GetDashboard400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.GetDashboard404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboard503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboard500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboard200JSONResponse(convert.Detail(p)), nil
}
