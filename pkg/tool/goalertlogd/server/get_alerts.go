package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetAlerts(
	x context.Context,
	r server.GetAlertsRequestObject,
) (server.GetAlertsResponseObject, error) {
	page, e := s.alertRecords(x, r.Params)

	if validation.Is(e) {
		return server.GetAlerts400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetAlerts500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAlerts200JSONResponse{
		Body: alertResponses(page.Records),
		Headers: server.GetAlerts200ResponseHeaders{
			Link: page.Link(constant.AlertFeedPath, reader.Page(r.Params.Limit)),
		},
	}, nil
}
