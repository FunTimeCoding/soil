package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
)

func (s *Server) GetAlertsByIdentifier(
	x context.Context,
	r server.GetAlertsByIdentifierRequestObject,
) (server.GetAlertsByIdentifierResponseObject, error) {
	records, e := s.service.AlertsByIdentifier(
		reader.Identifiers(r.Params.Identifier),
	)

	if e != nil {
		return server.GetAlertsByIdentifier500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetAlertsByIdentifier200JSONResponse(toResponse(records)), nil
}
