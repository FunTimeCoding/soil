package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) GetSilences(
	x context.Context,
	r server.GetSilencesRequestObject,
) (server.GetSilencesResponseObject, error) {
	p := r.Params
	instance, e := s.resolve(
		p.Instance,
		constant.AlertmanagerPeer,
		hasAlertmanager,
	)

	if e != nil {
		return s.getSilencesRefused(x, e), nil
	}

	expired := p.Expired != nil && *p.Expired
	v, e := s.alert.Silences(x, instance, expired, text(p.Filter))

	if e != nil {
		return s.getSilencesRefused(x, e), nil
	}

	return server.GetSilences200JSONResponse(
		*alert_convert.SilenceResult(v, number(p.Limit), number(p.Offset)),
	), nil
}
