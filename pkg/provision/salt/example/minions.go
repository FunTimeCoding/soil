package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/provision/salt"
)

func Minions(x context.Context) {
	c := salt.NewEnvironment()
	defer c.Close()
	result, e := c.Minions(x)

	if e != nil {
		console.Format("error: %v\n", e)

		return
	}

	for _, m := range result {
		console.Format(
			"%s (%s %s)\n",
			m.Identifier,
			m.OperatingSystem,
			m.OperatingSystemRelease,
		)
	}
}
