package dependency

import "github.com/funtimecoding/soil/pkg/prometheus"

func New(c *prometheus.Client) *Source {
	return &Source{client: c}
}
