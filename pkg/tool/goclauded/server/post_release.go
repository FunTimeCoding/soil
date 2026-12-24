package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostRelease(
	x context.Context,
	r server.PostReleaseRequestObject,
) (server.PostReleaseResponseObject, error) {
	identifier, e := s.roster.ResolveCallsign(x, r.Body.Callsign)

	if e != nil {
		return server.PostRelease500JSONResponse(*s.answer(x, e)), nil
	}

	if identifier == "" {
		return server.PostRelease404JSONResponse(
			*error_response.New(
				not_found.New(constant.SessionKind, r.Body.Callsign),
			),
		), nil
	}

	if e := s.roster.Release(x, identifier, r.Body.Callsign); e != nil {
		return server.PostRelease500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostRelease200Response{}, nil
}
