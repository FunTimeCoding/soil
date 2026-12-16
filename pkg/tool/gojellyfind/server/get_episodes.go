package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetEpisodes(
	x context.Context,
	r server.GetEpisodesRequestObject,
) (server.GetEpisodesResponseObject, error) {
	items, e := s.service.Episodes(x, r.Identifier)

	if validation.Is(e) {
		return server.GetEpisodes400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetEpisodes404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetEpisodes503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetEpisodes500JSONResponse(*s.answer(x, e)), nil
	}

	return server.GetEpisodes200JSONResponse(convertItems(items)), nil
}
