package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) DeleteSilence(
	x context.Context,
	r server.DeleteSilenceRequestObject,
) (server.DeleteSilenceResponseObject, error) {
	instance, e := s.resolve(
		r.Params.Instance,
		constant.AlertmanagerPeer,
		hasAlertmanager,
	)

	if e != nil {
		return s.deleteSilenceRefused(x, e), nil
	}

	if f := s.alert.DeleteSilence(x, instance, r.Identifier); f != nil {
		return s.deleteSilenceRefused(x, f), nil
	}

	return server.DeleteSilence204Response{}, nil
}
