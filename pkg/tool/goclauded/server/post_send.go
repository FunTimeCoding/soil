package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostSend(
	x context.Context,
	r server.PostSendRequestObject,
) (server.PostSendResponseObject, error) {
	var to []string

	if r.Body.To != nil {
		to = *r.Body.To
	}

	result, e := s.message.Send(
		x,
		r.Body.Callsign,
		to,
		r.Body.Body,
		deliveryMode(r.Body.Delivery),
	)

	if e != nil {
		if refusal.Is(e) {
			return server.PostSend400JSONResponse(*error_response.New(e)), nil
		}

		return server.PostSend500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostSend200JSONResponse{Immediate: result.Immediate()}, nil
}
