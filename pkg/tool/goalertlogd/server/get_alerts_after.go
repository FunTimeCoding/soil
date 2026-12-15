package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
)

func (s *Server) GetAlertsAfter(
	x context.Context,
	r server.GetAlertsAfterRequestObject,
) (server.GetAlertsAfterResponseObject, error) {
	records, e := s.service.NewerAlerts(
		uint(max(r.Params.Identifier, 0)),
		reader.Page(r.Params.Limit),
	)

	if e != nil {
		return server.GetAlertsAfter500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAlertsAfter200JSONResponse(toResponse(records)), nil
}
