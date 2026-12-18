package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
	"time"
)

func Label(x context.Context) {
	c := loki.NewEnvironment(false)
	defer c.Close()
	end := time.Now()
	start := end.AddDate(0, 0, -7)

	for _, l := range c.MustLabels(x, start, end) {
		console.Format("Label: %s\n", l)
		console.Format("  Values: %+v\n", c.MustLabelValues(x, start, end, l))
	}
}
