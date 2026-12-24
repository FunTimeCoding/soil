package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostCompaction(
	x context.Context,
	r server.PostCompactionRequestObject,
) (server.PostCompactionResponseObject, error) {
	trigger := ""

	if r.Body.Trigger != nil {
		trigger = *r.Body.Trigger
	}

	if e := s.roster.RecordCompaction(
		x,
		r.Body.Session,
		constant.CompactionPhase(r.Body.Phase),
		trigger,
	); e != nil {
		if validation.Is(e) {
			return server.PostCompaction400JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.PostCompaction500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostCompaction200Response{}, nil
}
