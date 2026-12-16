package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetAlerts(
	x context.Context,
	r server.GetAlertsRequestObject,
) (server.GetAlertsResponseObject, error) {
	records, e := s.alertRecords(r.Params)

	if validation.Is(e) {
		return server.GetAlerts400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetAlerts500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAlerts200JSONResponse(toResponse(records)), nil
}
