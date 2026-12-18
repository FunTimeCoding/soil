package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
)

func Series(x context.Context) {
	c := loki.NewEnvironment(false)
	defer c.Close()
	console.Format("Series: %s\n", c.MustSeries(x, `{container="bot"}`))
}
