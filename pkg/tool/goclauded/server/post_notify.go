package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/refusal"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) PostNotify(
	x context.Context,
	r server.PostNotifyRequestObject,
) (server.PostNotifyResponseObject, error) {
	delivered, e := s.message.SendNotification(
		x,
		r.Body.Callsign,
		r.Body.Source,
		r.Body.Body,
		deliveryMode(r.Body.Delivery),
	)

	if e != nil {
		if refusal.Is(e) {
			return server.PostNotify400JSONResponse(*error_response.New(e)), nil
		}

		if not_found.Is(e) {
			return server.PostNotify404JSONResponse(*error_response.New(e)), nil
		}

		return server.PostNotify500JSONResponse(*s.answer(x, e)), nil
	}

	return server.PostNotify200JSONResponse{Immediate: delivered}, nil
}
