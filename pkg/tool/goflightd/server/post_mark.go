package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostMark(
	x context.Context,
	r server.PostMarkRequestObject,
) (server.PostMarkResponseObject, error) {
	var label string
	var note string

	if r.Body != nil {
		label = r.Body.Label

		if r.Body.Note != nil {
			note = *r.Body.Note
		}
	}

	v, e := s.service.CreateMark(x, label, note)

	if validation.Is(e) {
		return server.PostMark400JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.PostMark500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostMark201JSONResponse(*markResponse(*v)), nil
}
