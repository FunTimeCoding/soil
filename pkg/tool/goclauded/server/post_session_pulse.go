package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSessionPulse(
	x context.Context,
	r server.PostSessionPulseRequestObject,
) (server.PostSessionPulseResponseObject, error) {
	delivered, e := s.message.SendPulse(
		x,
		r.Identifier,
		"",
		r.Body.Body,
		deliveryMode(r.Body.Delivery),
	)

	if e != nil {
		if refusal.Is(e) {
			return server.PostSessionPulse400JSONResponse(
				*error_response.New(e),
			), nil
		}

		if not_found.Is(e) {
			return server.PostSessionPulse404JSONResponse(
				*error_response.New(e),
			), nil
		}

		return server.PostSessionPulse500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostSessionPulse200JSONResponse{Immediate: delivered}, nil
}
