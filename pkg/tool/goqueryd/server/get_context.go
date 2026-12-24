package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/server"
)

func (s *Server) GetContext(
	x context.Context,
	_ server.GetContextRequestObject,
) (server.GetContextResponseObject, error) {
	entries, e := s.service.ListContexts(x)

	if e != nil {
		return server.GetContext500JSONResponse(*s.answer(x, e)), nil
	}

	result := make(server.GetContext200JSONResponse, len(entries))

	for i, v := range entries {
		result[i] = &server.ContextEntry{
			Collection:  v.Collection,
			PathPrefix:  v.PathPrefix,
			Description: v.Description,
		}
	}

	return result, nil
}
