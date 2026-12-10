package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
)

func (s *Server) GetDashboard(
	x context.Context,
	r server.GetDashboardRequestObject,
) (server.GetDashboardResponseObject, error) {
	p, e := s.service.Dashboard(x, r.Identifier)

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
