package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus"
)

func Metric(x context.Context) {
	console.Line("Metric")
	c := prometheus.NewEnvironment()
	defer c.Close()

	for _, m := range c.MustAllMetrics(x) {
		console.Format("  %s\n", m)
	}
}
