package base

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func (s *Server) prometheus(i *observability_instance.Instance) (face.PrometheusClient, error) {
	if s.Metric != nil && s.Metric.Has(i.Name) {
		return s.Metric.Instance(i.Name), nil
	}

	if s.Alert != nil && s.Alert.Has(i.Name) {
		return s.Alert.Instance(i.Name).Prometheus, nil
	}

	return nil, not_found.Format(constant.MissingPrometheusFormat, i.Name)
}
