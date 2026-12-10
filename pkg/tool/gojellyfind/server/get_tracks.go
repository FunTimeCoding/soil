package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
)

func (s *Server) GetTracks(
	x context.Context,
	r server.GetTracksRequestObject,
) (server.GetTracksResponseObject, error) {
	items, e := s.service.Tracks(x, r.Identifier)

	if validation.Is(e) {
		return server.GetTracks400JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.GetTracks503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.GetTracks500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetTracks200JSONResponse(convertItems(items)), nil
}
