package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/history_convert"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetHistory(
	x context.Context,
	r server.GetHistoryRequestObject,
) (server.GetHistoryResponseObject, error) {
	v, e := s.historyRecords(r.Params)

	if validation.Is(e) {
		return server.GetHistory400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetHistory500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetHistory200JSONResponse(history_convert.Records(v)), nil
}
