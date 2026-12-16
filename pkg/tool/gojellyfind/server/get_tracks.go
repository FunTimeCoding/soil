package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetTracks(
	x context.Context,
	r server.GetTracksRequestObject,
) (server.GetTracksResponseObject, error) {
	items, e := s.service.Tracks(x, r.Identifier)

	if validation.Is(e) {
		return server.GetTracks400JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetTracks503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetTracks500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetTracks200JSONResponse(convertItems(items)), nil
}
