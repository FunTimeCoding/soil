package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus"
)

func Label(x context.Context) {
	console.Line("Labels:")
	c := prometheus.NewEnvironment()
	defer c.Close()

	for _, m := range c.MustAllLabels(x) {
		console.Format("  %s\n", m)
	}
}
