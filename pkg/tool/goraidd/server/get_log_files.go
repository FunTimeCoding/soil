package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/server"
)

func (s *Server) GetLogFiles(
	x context.Context,
	_ server.GetLogFilesRequestObject,
) (server.GetLogFilesResponseObject, error) {
	files, e := s.service.LogFiles()

	if e != nil {
		return server.GetLogFiles500JSONResponse(*s.answer(x, e)), nil
	}

	result := make([]server.LogFile, 0, len(files))

	for _, f := range files {
		result = append(result, server.LogFile{Name: f.Name, Size: f.Size})
	}

	return server.GetLogFiles200JSONResponse(result), nil
}
