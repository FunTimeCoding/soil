package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
)

func Project(x context.Context) {
	c := sentry.NewEnvironment()
	defer c.Close()

	for _, p := range c.MustProjects(x) {
		console.Format("%+v\n", p)
	}
}
