package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) getAlertsRefused(
	x context.Context,
	e error,
) server.GetAlertsResponseObject {
	if not_selected.Is(e) || validation.Is(e) {
		return server.GetAlerts400JSONResponse{Error: e.Error()}
	}

	if not_found.Is(e) {
		return server.GetAlerts404JSONResponse{Error: e.Error()}
	}

	if unavailable.Is(e) {
		return server.GetAlerts503JSONResponse{Error: e.Error()}
	}

	return server.GetAlerts500JSONResponse(*s.answer(x, e))
}
