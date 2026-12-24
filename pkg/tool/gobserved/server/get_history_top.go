package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/history_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) GetHistoryTop(
	x context.Context,
	r server.GetHistoryTopRequestObject,
) (server.GetHistoryTopResponseObject, error) {
	v, e := s.history.Top(
		x,
		reader.Count(r.Params.N),
		historyWindow(r.Params.Start, r.Params.End),
	)

	if e != nil {
		return server.GetHistoryTop500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistoryTop200JSONResponse(history_convert.Tops(v)), nil
}
