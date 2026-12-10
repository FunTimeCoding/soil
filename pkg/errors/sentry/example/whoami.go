package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
)

func Whoami() {
	x := context.Background()
	c := sentry.NewEnvironment()
	defer c.Close()
	u := c.MustWhoami(x)
	console.Format("User: %+v\n", u)
}
