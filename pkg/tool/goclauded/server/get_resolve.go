package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetResolve(
	x context.Context,
	r server.GetResolveRequestObject,
) (server.GetResolveResponseObject, error) {
	result, e := s.roster.ResolveSessionIdentifier(x, r.Params.Query)

	if e != nil {
		return server.GetResolve500JSONResponse(*s.answer(x, e)), nil
	}

	if result.Ambiguous() {
		var matches []server.ResolveMatch

		for _, m := range result.Matches {
			entry := server.ResolveMatch{
				Identifier: m.Identifier,
				Field:      m.Field,
			}

			if m.Name != "" {
				entry.Name = &m.Name
			}

			if m.Alias != "" {
				entry.Alias = &m.Alias
			}

			matches = append(matches, entry)
		}

		return server.GetResolve409JSONResponse{Matches: matches}, nil
	}

	if !result.Found() {
		return server.GetResolve404JSONResponse(
			*error_response.New(
				not_found.Format("session not found: %s", r.Params.Query),
			),
		), nil
	}

	return server.GetResolve200JSONResponse{Identifier: result.Identifier()}, nil
}
