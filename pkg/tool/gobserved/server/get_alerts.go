package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"strings"
)

func (s *Server) GetAlerts(
	x context.Context,
	r server.GetAlertsRequestObject,
) (server.GetAlertsResponseObject, error) {
	p := r.Params
	instance, e := s.resolve(
		p.Instance,
		constant.AlertmanagerPeer,
		hasAlertmanager,
	)

	if e != nil {
		return s.getAlertsRefused(x, e), nil
	}

	f := alert_filter.New()
	f.Receiver = text(p.Receiver)
	f.Active = p.Active
	f.Silenced = p.Silenced
	f.Inhibited = p.Inhibited
	f.Unprocessed = p.Unprocessed

	if v := text(p.Filter); v != "" {
		f.Filter = strings.Split(v, ",")
	}

	v, stat, e := s.alert.Alerts(x, instance, f)

	if e != nil {
		return s.getAlertsRefused(x, e), nil
	}

	return server.GetAlerts200JSONResponse(
		*alert_convert.AlertResult(v, stat, number(p.Limit), number(p.Offset)),
	), nil
}
