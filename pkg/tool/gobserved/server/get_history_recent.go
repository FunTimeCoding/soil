package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/history_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) GetHistoryRecent(
	x context.Context,
	r server.GetHistoryRecentRequestObject,
) (server.GetHistoryRecentResponseObject, error) {
	v, e := s.history.Recent(x, historyWindow(r.Params.Start, r.Params.End))

	if e != nil {
		return server.GetHistoryRecent500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistoryRecent200JSONResponse(history_convert.Records(v)), nil
}
