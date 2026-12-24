package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) ListHostEntries(
	x context.Context,
	r server.ListHostEntriesRequestObject,
) (server.ListHostEntriesResponseObject, error) {
	entries, e := s.service.HostEntries(r.Params.Host)

	if validation.Is(e) {
		return server.ListHostEntries400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.ListHostEntries500JSONResponse(*s.answer(x, e)), nil
	}

	result := server.ListHostEntries200JSONResponse{}

	for _, c := range entries {
		result = append(
			result,
			server.Entry{
				Identifier: c.Identifier,
				Path:       c.Path,
				Title:      c.Title,
				User:       c.User,
				Locator:    c.Locator,
				ModifyTime: c.ModifyTime,
			},
		)
	}

	return result, nil
}
