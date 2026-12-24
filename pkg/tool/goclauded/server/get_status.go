package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) GetStatus(
	x context.Context,
	_ server.GetStatusRequestObject,
) (server.GetStatusResponseObject, error) {
	findings, e := s.roster.Findings(x)

	if e != nil {
		return server.GetStatus500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetStatus200JSONResponse{
		Findings: statusFindings(findings),
	}, nil
}
