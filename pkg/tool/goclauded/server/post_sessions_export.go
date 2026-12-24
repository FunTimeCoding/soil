package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
)

func (s *Server) PostSessionsExport(
	x context.Context,
	_ server.PostSessionsExportRequestObject,
) (server.PostSessionsExportResponseObject, error) {
	var paths []string

	for _, v := range s.transcript.Sessions() {
		path, e := s.transcript.ExportSession(x, v)

		if e != nil {
			return server.PostSessionsExport500JSONResponse(*s.answer(x, e)), nil
		}

		paths = append(paths, path)
	}

	return server.PostSessionsExport200JSONResponse{Paths: paths}, nil
}
