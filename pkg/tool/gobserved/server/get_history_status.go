package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func (s *Server) GetHistoryStatus(
	x context.Context,
	_ server.GetHistoryStatusRequestObject,
) (server.GetHistoryStatusResponseObject, error) {
	v, e := s.history.Status(x)

	if e != nil {
		return server.GetHistoryStatus500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.GetHistoryStatus200JSONResponse{
		TotalRecords:     v.Total,
		LatestIdentifier: int(v.LatestIdentifier),
	}

	if read := s.overview.LastRead(); !read.IsZero() {
		result.LastPoll = new(read.Format(time.RFC3339))
	}

	return result, nil
}
