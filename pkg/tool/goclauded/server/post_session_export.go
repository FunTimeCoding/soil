package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSessionExport(
	x context.Context,
	r server.PostSessionExportRequestObject,
) (server.PostSessionExportResponseObject, error) {
	e := s.transcript.Resolve(r.Identifier)

	if e.Identifier == "" {
		return server.PostSessionExport404JSONResponse(
			*error_response.New(
				not_found.Format("session not found: %s", r.Identifier),
			),
		), nil
	}

	return server.PostSessionExport200JSONResponse{
		Paths: []string{s.transcript.ExportSession(e)},
	}, nil
}
