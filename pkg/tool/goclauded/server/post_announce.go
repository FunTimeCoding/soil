package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostAnnounce(
	x context.Context,
	r server.PostAnnounceRequestObject,
) (server.PostAnnounceResponseObject, error) {
	var files string

	if r.Body.Files != nil {
		files = join.NewLine(*r.Body.Files)
	}

	identifier, e := s.roster.ResolveCallsign(x, r.Body.Callsign)

	if e != nil {
		return server.PostAnnounce500JSONResponse(*s.answer(x, e)), nil
	}

	if e := s.roster.Announce(
		x,
		identifier,
		r.Body.Callsign,
		r.Body.Topic,
		files,
	); e != nil {
		if not_found.Is(e) {
			return server.PostAnnounce404JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.PostAnnounce500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostAnnounce200Response{}, nil
}
