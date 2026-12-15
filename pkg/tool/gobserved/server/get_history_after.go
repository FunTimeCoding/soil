package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/history_convert"
)

func (s *Server) GetHistoryAfter(
	x context.Context,
	r server.GetHistoryAfterRequestObject,
) (server.GetHistoryAfterResponseObject, error) {
	v, e := s.history.Newer(
		uint(max(r.Params.Identifier, 0)),
		reader.Page(r.Params.Limit),
	)

	if e != nil {
		return server.GetHistoryAfter500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistoryAfter200JSONResponse(history_convert.Records(v)), nil
}
