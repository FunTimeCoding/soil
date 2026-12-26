package option

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
)

func BuildPrometheus(i *observability_instance.Instance) (face.PrometheusClient, error) {
	c := i.Prometheus

	if c == nil {
		return nil, not_found.Format(constant.MissingPrometheusFormat, i.Name)
	}

	l := c.LinkEndpoint()

	return prometheus.New(
		c.Host,
		c.Port,
		c.Secure,
		c.User,
		c.Password,
		prometheus.WithLink(l.Host, l.Port, l.Secure),
	), nil
}
