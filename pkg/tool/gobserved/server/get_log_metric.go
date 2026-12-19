package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/log_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func (s *Server) GetLogMetric(
	x context.Context,
	r server.GetLogMetricRequestObject,
) (server.GetLogMetricResponseObject, error) {
	p := r.Params

	if p.Query == "" {
		return s.getLogMetricRefused(x, validation.New("query is required")), nil
	}

	instance, e := s.resolve(p.Instance, constant.LokiPeer, hasLoki)

	if e != nil {
		return s.getLogMetricRefused(x, e), nil
	}

	v, e := s.log.Metric(x, instance, p.Query)

	if e != nil {
		return s.getLogMetricRefused(x, e), nil
	}

	return server.GetLogMetric200JSONResponse(
		*log_convert.MetricResult(v, number(p.Limit), number(p.Offset)),
	), nil
}
