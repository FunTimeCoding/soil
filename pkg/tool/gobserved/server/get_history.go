package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/history_convert"
)

func (s *Server) GetHistory(
	x context.Context,
	r server.GetHistoryRequestObject,
) (server.GetHistoryResponseObject, error) {
	v, e := s.history.ByName(r.Params.Name)

	if e != nil {
		return server.GetHistory500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistory200JSONResponse(history_convert.Records(v)), nil
}
