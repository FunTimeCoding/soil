package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
)

func Statistic(x context.Context) {
	c := loki.NewEnvironment(true)
	defer c.Close()
	console.Format("Statistic: %s", c.MustStatistic(x, `{namespace!=""}`))
}
