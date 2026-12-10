package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
)

func (s *Server) SetVolume(
	x context.Context,
	r server.SetVolumeRequestObject,
) (server.SetVolumeResponseObject, error) {
	e := s.service.SetVolume(x, r.Identifier, r.Body.Level)

	if validation.Is(e) {
		return server.SetVolume400JSONResponse{Error: e.Error()}, nil
	}

	if not_found.Is(e) {
		return server.SetVolume404JSONResponse{Error: e.Error()}, nil
	}

	if unavailable.Is(e) {
		return server.SetVolume503JSONResponse{Error: e.Error()}, nil
	}

	if e != nil {
		return server.SetVolume500JSONResponse(*s.answer(x, e)), nil
	}

	return server.SetVolume204Response{}, nil
}
