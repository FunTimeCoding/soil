package option

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
)

func BuildPrometheus(i *instance.Instance) (face.PrometheusClient, error) {
	c := i.Prometheus

	if c == nil {
		return nil, not_found.Format("instance %s has no prometheus", i.Name)
	}

	var o []prometheus.Option

	if l := c.Link; l.Host != "" {
		o = append(o, prometheus.WithLink(l.Host, l.Port, l.Secure))
	}

	return prometheus.New(c.Host, c.Port, c.Secure, c.User, c.Password, o...), nil
}
