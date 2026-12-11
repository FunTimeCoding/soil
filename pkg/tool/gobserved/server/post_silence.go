package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/silence_request"
)

func (s *Server) PostSilence(
	x context.Context,
	r server.PostSilenceRequestObject,
) (server.PostSilenceResponseObject, error) {
	if r.Body == nil {
		return s.postSilenceRefused(x, validation.New("body is required")), nil
	}

	instance, e := s.resolve(
		r.Params.Instance,
		constant.AlertmanagerPeer,
		hasAlertmanager,
	)

	if e != nil {
		return s.postSilenceRefused(x, e), nil
	}

	v, e := s.alert.SetSilence(
		x,
		instance,
		silence_request.New(
			r.Body.Alert,
			text(r.Body.Matchers),
			text(r.Body.Comment),
			text(r.Body.Duration),
		),
	)

	if e != nil {
		return s.postSilenceRefused(x, e), nil
	}

	return server.PostSilence201JSONResponse{Identifier: v}, nil
}
