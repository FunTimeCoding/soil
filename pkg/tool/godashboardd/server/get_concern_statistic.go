package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/generated/server"
)

func (s *Server) GetConcernStatistic(
	context.Context,
	server.GetConcernStatisticRequestObject,
) (server.GetConcernStatisticResponseObject, error) {
	b := s.overview.Board()

	return server.GetConcernStatistic200JSONResponse{
		Cards:    b.CardCount(),
		Complete: b.Complete(),
	}, nil
}
