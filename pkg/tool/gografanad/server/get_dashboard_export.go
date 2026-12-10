package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/convert"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/server"
)

func (s *Server) GetDashboardExport(
	x context.Context,
	r server.GetDashboardExportRequestObject,
) (server.GetDashboardExportResponseObject, error) {
	v, e := s.service.Export(x, r.Identifier)

	if not_found.Is(e) {
		return server.GetDashboardExport404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetDashboardExport503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetDashboardExport500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetDashboardExport200JSONResponse(convert.Export(v)), nil
}
