package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus"
)

func Status(x context.Context) {
	c := prometheus.NewEnvironment()
	defer c.Close()
	console.Format("Status: %+v\n", c.MustStatus(x))
}
