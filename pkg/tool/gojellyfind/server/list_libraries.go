package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListLibraries(
	x context.Context,
	_ server.ListLibrariesRequestObject,
) (server.ListLibrariesResponseObject, error) {
	libraries, e := s.service.Libraries(x)

	if unavailable.Is(e) {
		return server.ListLibraries503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListLibraries500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.ListLibraries200JSONResponse

	for _, l := range libraries {
		row := &server.Library{Id: l.Identifier, Name: l.Name}

		if l.CollectionType != "" {
			row.CollectionType = new(l.CollectionType)
		}

		result = append(result, row)
	}

	return result, nil
}
