package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus/loki"
)

func Query(x context.Context) {
	c := loki.NewEnvironment(false)
	defer c.Close()
	console.Format(
		"Query: %+v\n",
		c.MustQuery(x, `rate({namespace="example"}[5m])`),
	)
}
