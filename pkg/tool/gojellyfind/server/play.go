package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) Play(
	x context.Context,
	r server.PlayRequestObject,
) (server.PlayResponseObject, error) {
	var command string

	if r.Body.PlayCommand != nil {
		command = *r.Body.PlayCommand
	}

	var start int64

	if r.Body.StartPositionTicks != nil {
		start = *r.Body.StartPositionTicks
	}

	e := s.service.Play(x, r.Identifier, r.Body.ItemIds, command, start)

	if validation.Is(e) {
		return server.Play400JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.Play404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.Play503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.Play500JSONResponse(*s.answer(x, e)), nil
	}

	return server.Play204Response{}, nil
}
