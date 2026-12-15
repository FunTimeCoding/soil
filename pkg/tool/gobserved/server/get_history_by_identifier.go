package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/history_convert"
)

func (s *Server) GetHistoryByIdentifier(
	x context.Context,
	r server.GetHistoryByIdentifierRequestObject,
) (server.GetHistoryByIdentifierResponseObject, error) {
	v, e := s.history.ByIdentifiers(reader.Identifiers(r.Params.Identifier))

	if e != nil {
		return server.GetHistoryByIdentifier500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistoryByIdentifier200JSONResponse(
		history_convert.Records(v),
	), nil
}
